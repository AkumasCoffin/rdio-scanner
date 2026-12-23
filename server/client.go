// Copyright (C) 2019-2022 Chrystian Huot <chrystian.huot@saubeo.solutions>
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program.  If not, see <http://www.gnu.org/licenses/>

package main

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"path"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
)

type Client struct {
	Access     *Access
	AuthCount  int
	Controller *Controller
	Conn       *websocket.Conn
	Send       chan *Message
	Systems    []System
	GroupsMap  GroupsMap
	TagsMap    TagsMap
	Livefeed   *Livefeed
	SystemsMap SystemsMap
	request    *http.Request
	// Overlay is true for the /stream OBS overlay page. It still receives
	// calls, but is excluded from the listener count so a user running both
	// the main page and /stream isn't counted twice.
	Overlay bool
	// closed is set by the writer goroutine as it exits, so enqueue stops
	// handing messages to a channel nobody is draining any more.
	closed atomic.Bool
	// dropped counts messages shed by enqueue because the send buffer was
	// full. Reported once on disconnect — never logged from the emit path,
	// which runs under Clients.mutex.
	dropped atomic.Uint64
	// sent remembers the calls this client was recently sent live, so a call
	// that turns out to be patched can go to the listeners it missed and to
	// nobody twice. See Clients.EmitMissedCall.
	sent recentCalls
}

// recentCallsSize only has to outlast the gap between the copies of one
// patched transmission, which is seconds.
const recentCallsSize = 512

// recentCalls is a fixed-size memory of call ids, oldest forgotten first.
type recentCalls struct {
	ids   [recentCallsSize]uint
	next  int
	mutex sync.Mutex
}

func (recent *recentCalls) add(id uint) {
	recent.mutex.Lock()
	defer recent.mutex.Unlock()

	recent.ids[recent.next] = id
	recent.next = (recent.next + 1) % recentCallsSize
}

func (recent *recentCalls) has(id uint) bool {
	recent.mutex.Lock()
	defer recent.mutex.Unlock()

	// Zero marks an unused slot; no stored call has it.
	return id != 0 && slices.Contains(recent.ids[:], id)
}

// enqueue hands a message to this client's writer goroutine. It NEVER blocks:
// if the send buffer is full (a stalled socket, or a writer goroutine that has
// already exited) the message is dropped and false returned.
//
// Blocking here used to deadlock the whole server. The emit helpers below run
// under Clients.mutex.RLock(), so a blocked send held that read lock forever,
// which in turn blocked Clients.Remove() on the write lock — so the stalled
// client could never be reaped, and Go's RWMutex then starves every subsequent
// RLock() too. The shared clientEmitQueue dispatcher wedged, its 8192-deep
// buffer filled, and the single ingest goroutine blocked behind it: no calls
// stored, no calls broadcast, while the frozen client map kept reporting the
// last known listener count. One unresponsive listener was enough.
//
// Dropping a message only degrades the one client that can't keep up. Its
// socket is torn down by the read/write deadlines soon after regardless.
func (client *Client) enqueue(message *Message) bool {
	if client.closed.Load() {
		return false
	}

	select {
	case client.Send <- message:
		return true
	default:
		client.dropped.Add(1)
		return false
	}
}

func (client *Client) Init(controller *Controller, request *http.Request, conn *websocket.Conn) error {
	const (
		pongWait   = 60 * time.Second
		pingPeriod = pongWait / 10 * 9
		writeWait  = 10 * time.Second
	)

	if conn == nil {
		return errors.New("client.init: no websocket connection")
	}

	if controller.Clients.Count() >= int(controller.Options.MaxClients) {
		conn.Close()
		return nil
	}

	client.Access = &Access{}
	client.Controller = controller
	client.Conn = conn
	client.Livefeed = NewLivefeed()
	client.Send = make(chan *Message, 8192)
	client.request = request
	// A display surface rather than a listener, so it is not counted as one.
	//
	// The path check is a fallback for the built-in overlay, which connects its
	// WebSocket to /stream. It cannot survive that feature becoming a plugin
	// free to choose its own path, so a client can also declare itself with an
	// OVL message once connected — which is what a plugin does. Both work; the
	// path form stays until nothing ships at /stream by convention any more.
	client.Overlay = path.Base(request.URL.Path) == "stream"

	go func() {
		defer func() {
			controller.Unregister <- client

			// Surface shed messages here rather than from enqueue: this runs
			// once per disconnect, off the emit path and outside
			// Clients.mutex, so it can afford LogEvent's database write.
			dropped := ""
			if n := client.dropped.Load(); n > 0 {
				dropped = fmt.Sprintf(" (%d message(s) dropped, send buffer full)", n)
			}

			if len(client.Access.Ident) > 0 {
				controller.Logs.LogEvent(LogLevelInfo, fmt.Sprintf("listener disconnected from ip %s with ident %s%s", client.GetRemoteAddr(), client.Access.Ident, dropped))

			} else {
				controller.Logs.LogEvent(LogLevelInfo, fmt.Sprintf("listener disconnected from ip %s%s", client.GetRemoteAddr(), dropped))
			}

			client.Conn.Close()
		}()

		client.Conn.SetReadDeadline(time.Now().Add(pongWait))

		client.Conn.SetPongHandler(func(string) error {
			client.Conn.SetReadDeadline(time.Now().Add(pongWait))
			return nil
		})

		for {
			_, b, err := client.Conn.ReadMessage()
			if err != nil {
				return
			}

			message := &Message{}
			if err = message.FromJson(b); err != nil {
				log.Println(fmt.Errorf("client.message.fromjson: %v", err))
				continue
			}

			if err = client.Controller.ProcessMessage(client, message); err != nil {
				log.Println(fmt.Errorf("client.processmessage: %v", err))
				continue
			}
		}
	}()

	go func() {
		ticker := time.NewTicker(pingPeriod)

		timer := time.AfterFunc(pongWait, func() {
			client.Conn.Close()
		})

		defer func() {
			ticker.Stop()

			if timer != nil {
				timer.Stop()
			}

			// Mark the client dead before draining so enqueue stops adding to
			// a channel that no longer has a consumer. Closing client.Send is
			// deliberately NOT done — concurrent senders would panic on a
			// closed channel; enqueue's non-blocking default case is what
			// keeps them safe instead.
			client.closed.Store(true)

			client.Conn.Close()

			// Shed anything already buffered (including sends that raced the
			// flag above) so the queued *Message values, each holding a call
			// payload, don't sit around until the Client itself is collected.
			for {
				select {
				case <-client.Send:
				default:
					return
				}
			}
		}()

		for {
			select {
			case message, ok := <-client.Send:
				if !ok {
					return
				}

				if message.Command == MessageCommandConfig {
					if timer != nil {
						timer.Stop()
						timer = nil

						controller.Register <- client

						if len(client.Access.Ident) > 0 {
							controller.Logs.LogEvent(LogLevelInfo, fmt.Sprintf("new listener from ip %s with ident %s", client.GetRemoteAddr(), client.Access.Ident))

						} else {
							controller.Logs.LogEvent(LogLevelInfo, fmt.Sprintf("new listener from ip %s", client.GetRemoteAddr()))
						}
					}
				}

				b, err := message.ToJson()
				if err != nil {
					log.Println(fmt.Errorf("client.message.tojson: %v", err))

				} else {
					client.Conn.SetWriteDeadline(time.Now().Add(writeWait))

					if err = client.Conn.WriteMessage(websocket.TextMessage, b); err != nil {
						return
					}
				}

			case <-ticker.C:
				client.Conn.SetWriteDeadline(time.Now().Add(writeWait))

				if err := client.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
					return
				}
			}
		}
	}()

	return nil
}

func (client *Client) GetRemoteAddr() string {
	return GetRemoteAddr(client.request)
}

func (client *Client) SendConfig(groups *Groups, options *Options, systems *Systems, tags *Tags) {
	// Clients without a restricted access scope (the common case) all see
	// the same systems/groups/tags view. Reuse a single cached build
	// instead of rebuilding for every WebSocket connection.
	unrestricted := client.Access == nil ||
		client.Access.Systems == nil ||
		(isString(client.Access.Systems) && client.Access.Systems == "*")

	if unrestricted && client.Controller != nil {
		cached := client.Controller.getUnrestrictedConfigCache()
		client.SystemsMap = cached.SystemsMap
		client.GroupsMap = cached.GroupsMap
		client.TagsMap = cached.TagsMap
	} else {
		client.SystemsMap = systems.GetScopedSystems(client, groups, tags, options.SortTalkgroups)
		client.GroupsMap = groups.GetGroupsMap(&client.SystemsMap)
		client.TagsMap = tags.GetTagsMap(&client.SystemsMap)
	}

	var payload = map[string]any{
		"alerts":             Alerts,
		"branding":           options.Branding,
		"dimmerDelay":        options.DimmerDelay,
		"dualLed":            options.DualLed,
		"wigWagLed":          options.WigWagLed,
		"email":              options.Email,
		"groups":             client.GroupsMap,
		"keypadBeeps":        GetKeypadBeeps(options),
		"playbackGoesLive":   options.PlaybackGoesLive,
		"showListenersCount": options.ShowListenersCount,
		"sortByGroups":       options.SortByGroups,
		"sortByTags":         options.SortByTags,
		"systems":            client.SystemsMap,
		"tags":               client.TagsMap,
		"tagsToggle":         options.TagsToggle,
		"time12hFormat":      options.Time12hFormat,
	}

	if len(options.AfsSystems) > 0 {
		payload["afs"] = options.AfsSystems
	}

	if len(options.UmamiUrl) > 0 && len(options.UmamiWebsiteId) > 0 {
		payload["umamiUrl"] = options.UmamiUrl
		payload["umamiWebsiteId"] = options.UmamiWebsiteId
	}

	// Keys plugins asked to publish. Merged last but never allowed to overwrite
	// a core key — a plugin must not be able to change what the webapp thinks
	// its own settings are.
	if client.Controller != nil {
		for key, value := range client.Controller.PluginExposedConfig() {
			if _, taken := payload[key]; taken {
				continue
			}
			payload[key] = value
		}

		// The webapp needs to know which plugins have frontend code to load,
		// and it asks for this before it has an admin session.
		if entries := client.Controller.PluginWebEntries(); len(entries) > 0 {
			payload["plugins"] = entries
		}

		// Presence filters the search rail may offer, each named by the plugin
		// that registered the text behind it. Absent when nothing registers
		// one, which is how the filter disappears with its plugin instead of
		// lingering as a control over something no longer there.
		if filters := client.Controller.PluginSearchFilters(); len(filters) > 0 {
			payload["searchFilters"] = filters
		}
	}

	// Last word on what this client is configured with. After the plugin-exposed
	// keys above, because those are a declaration and this is a decision — a
	// plugin filtering here can see everything the client would have received,
	// including what other plugins published.
	if client.Controller != nil {
		payload = client.Controller.PluginDispatch.FilterClientConfig(payload, client)
	}

	client.enqueue(&Message{Command: MessageCommandConfig, Payload: payload})

	// Send the listener count immediately so the LCD doesn't show an empty
	// "L:" counter for the 3-15 s debounce window used by the controller's
	// register/unregister broadcaster.
	if options.ShowListenersCount && client.Controller != nil {
		client.SendListenersCount(client.Controller.Clients.CountListeners())
	}
}

func isString(v any) bool {
	_, ok := v.(string)
	return ok
}

func (client *Client) SendListenersCount(count int) {
	client.enqueue(&Message{
		Command: MessagecommandListenersCount,
		Payload: count,
	})
}

type Clients struct {
	Map   map[*Client]bool
	mutex sync.RWMutex
	// emitted remembers the calls that have gone out live, which tells a call
	// a listener missed from one the Delayer has yet to send.
	emitted recentCalls
}

func NewClients() *Clients {
	return &Clients{
		Map:   map[*Client]bool{},
		mutex: sync.RWMutex{},
	}
}

// accessIdentity is what makes two connections count as the same access.
//
// Pointer identity used to be the answer, and it quietly stopped being true the
// moment a plugin could scope an access: ScopeAccess and CheckAccess both hand
// back a clone, so every client held its own pointer, every comparison failed,
// AccessCount always returned 1, and the per-code connection limit never
// applied to anyone. Installing any plugin that registered on access.scope
// removed the limit for every access code on the server, with nothing said.
//
// The record's own identity is what was always meant: the row when it has one,
// otherwise the code the listener actually presented.
func accessIdentity(access *Access) (string, bool) {
	if access == nil {
		return "", false
	}

	if id, ok := jsonUint(access.Id); ok && id > 0 {
		return fmt.Sprintf("id:%d", id), true
	}

	if access.Code != "" {
		return "code:" + access.Code, true
	}

	return "", false
}

func (clients *Clients) AccessCount(client *Client) int {
	identity, ok := accessIdentity(client.Access)
	if !ok {
		return 0
	}

	count := 0

	clients.mutex.RLock()
	defer clients.mutex.RUnlock()

	for c := range clients.Map {
		if other, ok := accessIdentity(c.Access); ok && other == identity {
			count++
		}
	}

	return count
}

// OthersOnAccess counts the registered connections holding the given access,
// leaving out the one asking. It takes the access rather than reading the
// client's own, because the question is asked before the grant is attached.
func (clients *Clients) OthersOnAccess(client *Client, access *Access) int {
	identity, ok := accessIdentity(access)
	if !ok {
		return 0
	}

	count := 0

	clients.mutex.RLock()
	defer clients.mutex.RUnlock()

	for c := range clients.Map {
		if c == client {
			continue
		}
		if other, ok := accessIdentity(c.Access); ok && other == identity {
			count++
		}
	}

	return count
}

func (clients *Clients) Add(client *Client) {
	clients.mutex.Lock()
	defer clients.mutex.Unlock()

	clients.Map[client] = true
}

func (clients *Clients) Count() int {
	clients.mutex.RLock()
	defer clients.mutex.RUnlock()

	return len(clients.Map)
}

// CountListeners is the number of clients shown as "listeners" — every
// connection except /stream overlay pages (so opening /stream alongside the
// main page doesn't count as a second user).
func (clients *Clients) CountListeners() int {
	clients.mutex.RLock()
	defer clients.mutex.RUnlock()

	count := 0
	for c := range clients.Map {
		if !c.Overlay {
			count++
		}
	}

	return count
}

func (clients *Clients) EmitCall(call *Call, restricted bool) (recipients int) {
	if id, ok := callIdAsUint(call.Id); ok {
		clients.emitted.add(id)
	}

	return clients.emitCall(call, restricted, nil)
}

// HasMissedCall says whether any listener holds a talkgroup this call is now
// known to have been received on, without having been sent the call.
//
// The first copy of a patched transmission goes out the moment it lands,
// naming only its own talkgroup, so whoever holds just one of the others is
// passed over. False for a call that has not gone out at all: the Delayer is
// still holding it, and will send it with its full list when the hold ends.
func (clients *Clients) HasMissedCall(call *Call, restricted bool) bool {
	id, ok := callIdAsUint(call.Id)
	if !ok || !clients.emitted.has(id) {
		return false
	}

	clients.mutex.RLock()
	defer clients.mutex.RUnlock()

	for c := range clients.Map {
		if (!restricted || c.Access.HasAccess(call)) && c.Livefeed.IsEnabled(call) && !c.sent.has(id) {
			return true
		}
	}

	return false
}

// EmitMissedCall sends a call to only those listeners HasMissedCall is about.
func (clients *Clients) EmitMissedCall(call *Call, restricted bool) (recipients int) {
	id, ok := callIdAsUint(call.Id)
	if !ok {
		return 0
	}

	return clients.emitCall(call, restricted, func(c *Client) bool {
		return !c.sent.has(id)
	})
}

// emitCall sends a call to every listener who may hear it and has one of its
// talkgroups enabled, narrowed by only when that is given.
func (clients *Clients) emitCall(call *Call, restricted bool, only func(*Client) bool) (recipients int) {
	var dispatch *PluginDispatch

	// Collect the recipients under the lock, then release it before anything
	// slow happens. When no plugin is registered for call.emit this is the
	// original loop with one extra slice; when one is, the alternative would be
	// entering a JavaScript runtime once per listener while holding the lock
	// that connects and disconnects also need.
	clients.mutex.RLock()

	candidates := make([]*Client, 0, len(clients.Map))

	for c := range clients.Map {
		if (!restricted || c.Access.HasAccess(call)) && c.Livefeed.IsEnabled(call) && (only == nil || only(c)) {
			candidates = append(candidates, c)

			if dispatch == nil && c.Controller != nil {
				dispatch = c.Controller.PluginDispatch
			}
		}
	}

	clients.mutex.RUnlock()

	filtering := dispatch != nil && dispatch.Active(PointCallEmit)

	// One allowance for the whole fan-out. This loop is serial, on the single
	// goroutine draining the emit queue, and it is the only place in the server
	// where a plugin's cost is multiplied by the size of the audience.
	var (
		budget *pluginBudget
		shared map[string]any
	)

	if filtering {
		budget = newPluginBudget(pluginEmitCallBudget)
		// Built once for the whole fan-out: nothing in it varies by listener.
		shared = pluginCallValue(call, false)
	}

	id, identified := callIdAsUint(call.Id)

	for _, c := range candidates {
		if filtering && !dispatch.ShouldEmit(call, c, budget, shared) {
			continue
		}

		if c.enqueue(&Message{Command: MessageCommandCall, Payload: call}) && identified {
			c.sent.add(id)
		}
		recipients++
	}

	if skipped := budget.skipped(); skipped > 0 {
		dispatch.reportBudgetSpent(PointCallEmit, skipped, len(candidates))
	}

	return recipients
}

// EmitPatchUpdate tells listeners that a call they have already been sent was
// received on more talkgroups than it named at the time, and where it now
// sits.
//
// The live feed cannot get this right first time. The copies of a patched
// transmission arrive one per talkgroup, and the first is sent the moment it
// lands, while the others are still in flight — so the call goes out at once
// and is corrected here, rather than every listener paying a delay on every
// patched call for the chance that a sibling follows.
//
// Carries no audio and asks for nothing to be played. A listener with no such
// call ignores it, which is what makes it safe to send to everyone the access
// rules allow.
func (clients *Clients) EmitPatchUpdate(call *Call, restricted bool) {
	payload := map[string]any{
		"id":        call.Id,
		"patches":   call.Patches,
		"talkgroup": call.Talkgroup,
	}

	clients.mutex.RLock()

	candidates := make([]*Client, 0, len(clients.Map))

	for c := range clients.Map {
		// Deliberately not filtered by the livefeed selection the way EmitCall
		// is: a patched call can be promoted onto a talkgroup its recipient
		// does not hold, and the listener who was sent it is still the
		// listener who needs the correction.
		if !restricted || c.Access.HasAccess(call) {
			candidates = append(candidates, c)
		}
	}

	clients.mutex.RUnlock()

	for _, c := range candidates {
		c.enqueue(&Message{Command: MessageCommandPatch, Payload: payload})
	}
}

func (clients *Clients) EmitConfig(groups *Groups, options *Options, systems *Systems, tags *Tags, restricted bool) {
	// Snapshot under the lock, send outside it. SendConfig enters the
	// client.config point, so holding the read lock across this loop would keep
	// it for one plugin call per client — on a busy server that blocks the first
	// connect or disconnect, and Go's RWMutex then blocks every later reader
	// behind that writer, stalling emits and the register loop until the whole
	// broadcast finishes. EmitCall was restructured for exactly this reason;
	// this path was missed.
	clients.mutex.RLock()

	recipients := make([]*Client, 0, len(clients.Map))
	count := 0

	for c := range clients.Map {
		recipients = append(recipients, c)
		if !c.Overlay {
			count++
		}
	}

	clients.mutex.RUnlock()

	for _, c := range recipients {
		if restricted {
			c.enqueue(&Message{Command: MessageCommandPin})
		} else {
			c.SendConfig(groups, options, systems, tags)
		}

		if options.ShowListenersCount {
			c.SendListenersCount(count)
		}
	}
}

// EmitPluginMessage broadcasts a plugin-defined command. When scoped is true
// the message is only delivered to clients allowed to see the given
// system/talkgroup, which is what stops a plugin leaking data about restricted
// systems to listeners who can't see them.
//
// Like every other emit here, delivery is best effort — enqueue drops to
// clients that have fallen behind rather than blocking under Clients.mutex.
func (clients *Clients) EmitPluginMessage(message *Message, scoped bool, system uint, talkgroup uint, restricted bool) {
	probe := &Call{System: system, Talkgroup: talkgroup}

	clients.mutex.RLock()
	defer clients.mutex.RUnlock()

	for c := range clients.Map {
		if scoped && restricted && c.Access != nil && !c.Access.HasAccess(probe) {
			continue
		}
		c.enqueue(message)
	}
}

func (clients *Clients) EmitListenersCount() {
	clients.mutex.RLock()
	defer clients.mutex.RUnlock()

	count := 0
	for c := range clients.Map {
		if !c.Overlay {
			count++
		}
	}

	for c := range clients.Map {
		c.SendListenersCount(count)
	}
}

func (clients *Clients) Remove(client *Client) {
	clients.mutex.Lock()
	defer clients.mutex.Unlock()

	delete(clients.Map, client)
}
