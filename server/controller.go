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
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

type Controller struct {
	Admin          *Admin
	Api            *Api
	PublicApi      *PublicApi
	Calls          *Calls
	Config         *Config
	Database       *Database
	Delayer        *Delayer
	Accesses       *Accesses
	Apikeys        *Apikeys
	Dirwatches     *Dirwatches
	Downstreams    *Downstreams
	Patches        *Patches
	FFMpeg         *FFMpeg
	Groups         *Groups
	Listeners      *Listeners
	Logs           *Logs
	Options        *Options
	Plugins        *Plugins
	PluginDispatch *PluginDispatch
	PluginRpc      *PluginRpc
	PluginStore    *PluginStore
	Scheduler      *Scheduler
	Stats          *Stats
	Systems        *Systems
	Tags           *Tags
	// pluginFeatures caches which features each downstream advertises, so a
	// plugin speaking a server-to-server protocol doesn't re-probe per call.
	pluginFeatures *PluginFeatureCache
	// calLogThrottle rate-limits the per-request CAL diagnostic log lines
	// (not-found / access-denied) so bot traffic to dead share links can't
	// flood the logs table.
	calLogThrottle *LogThrottle
	// emitLogThrottle rate-limits the "queue is full" warning. The condition
	// that triggers it is thousands of calls deep, so an unthrottled line would
	// write a row per call into the database the server is already behind on.
	emitLogThrottle *LogThrottle
	Clients         *Clients
	Register        chan *Client
	Unregister      chan *Client
	Ingest          chan *Call
	// clientEmitQueue serializes broadcasts to live WebSocket listeners so
	// concurrent EmitCallToClients callers (single ingest goroutine + N
	// Delayer timer goroutines) can't race each other and reorder calls on
	// the wire. A single dispatcher drains it FIFO.
	clientEmitQueue chan *Call
	// downstreamEmitQueue is the same idea for forwarded-call HTTP POSTs to
	// downstream instances. Kept separate from clientEmitQueue because the
	// downstream path is slow (HTTP) and we don't want a slow downstream to
	// hold up local listener broadcasts.
	downstreamEmitQueue chan *Call
	running             bool

	// Cached "unrestricted access" view of the systems/groups/tags maps.
	// Most clients hit the server with no access code so they all get the
	// same payload — build it once and reuse it instead of re-scoping on
	// every CFG request.
	configCacheMu sync.RWMutex
	configCache   *configCache

	// pluginFieldCache holds the resolved call-field extensions. Read once per
	// call on the emit path; only a plugin starting or stopping changes it.
	pluginFieldCache atomic.Pointer[[]pluginResolvedField]
}

type configCache struct {
	SystemsMap SystemsMap
	GroupsMap  GroupsMap
	TagsMap    TagsMap
}

func NewController(config *Config) *Controller {
	controller := &Controller{
		Config:              config,
		Accesses:            NewAccesses(),
		Apikeys:             NewApikeys(),
		Calls:               NewCalls(),
		Dirwatches:          NewDirwatches(),
		Downstreams:         NewDownstreams(),
		Patches:             NewPatches(),
		FFMpeg:              NewFFMpeg(),
		Groups:              NewGroups(),
		Listeners:           NewListeners(),
		Logs:                NewLogs(),
		Options:             NewOptions(),
		Plugins:             NewPlugins(),
		Systems:             NewSystems(),
		Tags:                NewTags(),
		Clients:             NewClients(),
		Register:            make(chan *Client, 8192),
		Unregister:          make(chan *Client, 8192),
		Ingest:              make(chan *Call, 8192),
		clientEmitQueue:     make(chan *Call, 8192),
		downstreamEmitQueue: make(chan *Call, 8192),
	}

	controller.Admin = NewAdmin(controller)
	controller.Api = NewApi(controller)
	controller.PublicApi = NewPublicApi(controller)
	controller.Database = NewDatabase(config)
	controller.Delayer = NewDelayer(controller)
	controller.PluginDispatch = NewPluginDispatch(controller)
	controller.PluginRpc = NewPluginRpc(controller)
	controller.PluginStore = NewPluginStore(controller)
	// Plugins carries a Controller field that nothing ever set, so anything
	// reaching back through it silently did nothing.
	controller.Plugins.Controller = controller
	controller.pluginFeatures = NewPluginFeatureCache()
	controller.Scheduler = NewScheduler(controller)
	controller.Stats = NewStats(controller)
	// At most 5 CAL not-found/denied log lines per source IP per minute.
	controller.calLogThrottle = NewLogThrottle(5, time.Minute)
	// Once a minute per queue is enough to make a sustained problem obvious
	// without the log itself adding load.
	controller.emitLogThrottle = NewLogThrottle(1, time.Minute)

	controller.Logs.setDaemon(config.daemon)
	controller.Logs.setDatabase(controller.Database)

	return controller
}

// getUnrestrictedConfigCache returns the cached unrestricted scoping maps
// for the config payload, building (and remembering) them on first use.
// Invalidated whenever EmitConfig fires (after an admin save).
func (controller *Controller) getUnrestrictedConfigCache() *configCache {
	controller.configCacheMu.RLock()
	c := controller.configCache
	controller.configCacheMu.RUnlock()
	if c != nil {
		return c
	}

	controller.configCacheMu.Lock()
	defer controller.configCacheMu.Unlock()
	if controller.configCache != nil {
		return controller.configCache
	}

	// Build using a synthesized "no access code" probe so GetScopedSystems
	// returns the full set.
	probe := &Client{Access: &Access{}}
	systems := controller.Systems.GetScopedSystems(probe, controller.Groups, controller.Tags, controller.Options.SortTalkgroups)
	groups := controller.Groups.GetGroupsMap(&systems)
	tags := controller.Tags.GetTagsMap(&systems)
	controller.configCache = &configCache{
		SystemsMap: systems,
		GroupsMap:  groups,
		TagsMap:    tags,
	}
	return controller.configCache
}

// InvalidateConfigCache wipes the cached unrestricted maps. Call after any
// change to systems / groups / tags / options that affects the config
// payload.
func (controller *Controller) InvalidateConfigCache() {
	controller.configCacheMu.Lock()
	controller.configCache = nil
	controller.configCacheMu.Unlock()
}

// EmitCallToDownstreams forwards a call to configured downstream servers.
// Bypasses the Delayer — downstreams receive calls immediately on ingest so
// transcript-forward setups don't add network/Delayer time on top of each
// other, and downstream-side delays (if any) stay the responsibility of the
// downstream's own admin config.
//
// Serialized through downstreamEmitQueue + a single dispatcher in Start() so
// concurrent callers (multiple IngestCall paths, Delayer timers) can't race
// and reorder forwarded calls between downstream servers.
func (controller *Controller) EmitCallToDownstreams(call *Call) {
	select {
	case controller.downstreamEmitQueue <- call:
	default:
		controller.reportQueueFull("downstream", call)
	}
}

// EmitCallToClients pushes a call to live WebSocket listeners. Subject to the
// Delayer's per-talkgroup/per-system hold so listener UX matches the
// configured rebroadcast delay.
//
// Serialized through clientEmitQueue + a single dispatcher in Start() so
// concurrent emit paths (delay=0 ingest + Delayer timer fires + Start()
// catchup) can't reorder messages on the per-client WS connections.
func (controller *Controller) EmitCallToClients(call *Call) {
	select {
	case controller.clientEmitQueue <- call:
	default:
		controller.reportQueueFull("listener", call)
	}
}

// EmitPatchUpdateToClients corrects a call already sent to listeners, once its
// siblings have joined it.
//
// Goes through the same queue as the call itself, so the correction cannot
// overtake what it corrects — a listener that has not been sent the call yet
// has nothing to apply it to and would drop it.
func (controller *Controller) EmitPatchUpdateToClients(id uint) {
	call, err := controller.Calls.GetCallMeta(id, controller.Database)
	if err != nil {
		controller.Logs.LogEvent(LogLevelError, fmt.Sprintf("controller.emitpatchupdate: %v", err))
		return
	}

	call.Id = id
	call.patchUpdate = true

	select {
	case controller.clientEmitQueue <- call:
	default:
		// Losing this costs a display the patch flag until the call is opened
		// in search, where it is read from the record. The call itself is
		// stored and correct either way.
		controller.reportQueueFull("listener", call)
	}
}

// dispatchToClients sends one entry of the client emit queue. Called only by
// that queue's dispatcher, which is what keeps every listener's order the same.
func (controller *Controller) dispatchToClients(call *Call) {
	// A correction to a call already sent, not a call to play: no
	// audio, no plugin fields, no emit filtering — just the record as
	// it now stands, put on the displays already showing it. Whoever
	// was not sent the call, and now should be, gets the call itself.
	if call.patchUpdate {
		controller.Clients.EmitPatchUpdate(call, controller.Accesses.IsRestricted())
		controller.emitMissedCall(call)
		return
	}

	// Fill in plugin-contributed fields on the way out, so a value a
	// plugin has already computed reaches the live feed — and Android,
	// which reads those fields inline off the call payload.
	controller.ApplyPluginFields(call)

	// Shape the payload once, here, rather than once per listener: the
	// JSON of a call is the same for everyone receiving it.
	controller.PluginDispatch.FilterCallPayload(call)

	recipients := controller.Clients.EmitCall(call, controller.Accesses.IsRestricted())

	controller.PluginDispatch.NotifyEmitted(call, recipients)
}

// emitMissedCall sends a call that has just turned out to be patched to the
// listeners who hold one of its talkgroups but not the one it first arrived
// on. They were passed over when it went out, and the correction alone is
// about a call they do not have.
//
// Runs on the client emit dispatcher. The audio is only read when somebody is
// actually missing the call. call.emitted is not raised again: it reports a
// call going out, and this one already has.
func (controller *Controller) emitMissedCall(update *Call) {
	restricted := controller.Accesses.IsRestricted()

	if !controller.Clients.HasMissedCall(update, restricted) {
		return
	}

	id, ok := callIdAsUint(update.Id)
	if !ok {
		return
	}

	call, err := controller.Calls.GetCall(id, controller.Database)
	if err != nil {
		controller.Logs.LogEvent(LogLevelError, fmt.Sprintf("controller.emitmissedcall: %v", err))
		return
	}

	controller.ApplyPluginFields(call)
	controller.PluginDispatch.FilterCallPayload(call)
	controller.Clients.EmitMissedCall(call, restricted)
}

// patchDownstreamGrace is how long a patched call waits for its siblings on
// top of its patch's own delay.
//
// The delay says how far apart the recorders may stamp one transmission; this
// covers the rest — the copies are separate uploads, so they also arrive apart
// and are ingested one after another. Small on purpose: a downstream waiting a
// couple of seconds for a correct call is fine, a downstream waiting on every
// patched call for a sibling that is not coming is not.
const patchDownstreamGrace = 2 * time.Second

// forwardPatchedDownstream forwards a patched call once its siblings have had
// their chance to join it.
//
// Works on a copy taken here, on the ingest goroutine, because the original
// goes on to the Delayer and the listener emit and must not be rewritten from
// under them. Only the timer touches the copy.
//
// A restart inside the window drops the forward. Downstream sends have no
// retry queue to begin with — a failed send is logged and gone — so this is
// the same exposure a moment earlier, and the call itself is stored either
// way.
func (controller *Controller) forwardPatchedDownstream(call *Call, window time.Duration) {
	forwarded := *call

	time.AfterFunc(window+patchDownstreamGrace, func() {
		if err := controller.Calls.RefreshPatchState(&forwarded, controller.Database); err != nil {
			controller.Logs.LogEvent(LogLevelError, fmt.Sprintf("controller.forwardpatcheddownstream: %v", err))
		}

		controller.EmitCallToDownstreams(&forwarded)
	})
}

// QueueIngest hands a call to the ingest goroutine, or says it could not.
//
// Every caller has something better to do than wait. The upload handler can
// tell the recorder to retry; dirwatch can leave the file on disk. Blocking
// meant a stalled ingest goroutine propagated all the way back to
// trunk-recorder, which times out and throws the audio away — losing the call
// outright, which is the one thing the system exists to prevent.
func (controller *Controller) QueueIngest(call *Call) error {
	select {
	case controller.Ingest <- call:
		return nil
	default:
		return fmt.Errorf("the ingest queue is full (%d calls waiting); the server is not keeping up", cap(controller.Ingest))
	}
}

// reportQueueFull records a delivery queue overflowing, without becoming part
// of the problem.
//
// Dropping here is deliberate, and it is the lesser of the two losses. These
// queues are drained by a single dispatcher that a slow plugin can stall, and
// they are fed from the ingest goroutine — so blocking on a full one stops
// ingest, and stopping ingest loses every call that follows rather than one
// broadcast. A dropped emit costs listeners a call on the live feed; the call
// itself is already stored and searchable.
//
// A full queue means thousands of calls are already backed up, so the log is
// throttled: unthrottled it would write a row per call into the same database
// the server is struggling to keep up with.
func (controller *Controller) reportQueueFull(queue string, call *Call) {
	if !controller.emitLogThrottle.Allow(queue) {
		return
	}

	controller.Logs.LogEvent(LogLevelWarn, fmt.Sprintf(
		"%s queue is full; dropping the broadcast for system %d talkgroup %d. The call is stored — whatever drains that queue is too slow, most likely a plugin.",
		queue, call.System, call.Talkgroup,
	))
}

// EmitCall is the legacy "do both" path. Preserved for any external/future
// callers but no longer used internally — Delayer fires EmitCallToClients;
// IngestCall fires EmitCallToDownstreams synchronously on ingest.
func (controller *Controller) EmitCall(call *Call) {
	controller.EmitCallToDownstreams(call)
	controller.EmitCallToClients(call)
}

func (controller *Controller) EmitConfig() {
	controller.InvalidateConfigCache()
	go controller.Clients.EmitConfig(controller.Groups, controller.Options, controller.Systems, controller.Tags, controller.Accesses.IsRestricted())
	go controller.Admin.BroadcastConfig()
}

// PluginExposedConfig collects the keys running plugins want included in the
// CFG payload sent to webapp clients. Keys are namespaced by nothing — a plugin
// picks its own names — so a later plugin wins a collision, which is visible
// and debuggable rather than silently merged.
func (controller *Controller) PluginExposedConfig() map[string]any {
	exposed := map[string]any{}

	for _, plugin := range controller.Plugins.Enabled() {
		if plugin.runtime == nil {
			continue
		}
		for key, value := range plugin.runtime.ExposedConfig() {
			exposed[key] = value
		}
	}

	return exposed
}

// applyPatch records that this call belongs to a declared patch: the
// talkgroup it arrived on joins its received list. The call stays exactly
// where it arrived — no talkgroup is ever claimed by configuration alone.
// The configured primary and secondary matter later, as promotion targets:
// when a copy really arrives on one of them, the stored call moves up
// (see homeRank). A transmission heard only on ordinary members simply
// stays on the first one that received it.
//
// Displays skip the call's own talkgroup when naming its patches, so a call
// received on a single member still reads as unpatched.
func applyPatch(patch *Patch, call *Call) bool {
	if patch == nil || call == nil {
		return false
	}

	call.Patches = mergePatches(call.Patches, []uint{call.Talkgroup})

	return true
}

// normalizeReportedPatches canonicalizes a call's patch list: whatever shape
// the recorder sent, minus the call's own talkgroup.
//
// Recorders sometimes announce a patch that only ever covers the talkgroup the
// call is already on — a patches list of exactly [own talkgroup]. That is an
// announcement, not a patch: the transmission went over one talkgroup, and
// flagging it PATCH on every display was noise. Removing the own id makes such
// a list empty, which is the honest record; a real patch keeps its other
// members and reads exactly as before, since every display already skips the
// own talkgroup when naming them.
func normalizeReportedPatches(patches any, own uint) []uint {
	merged := mergePatches(patches, nil)
	out := make([]uint, 0, len(merged))

	for _, id := range merged {
		if id != own {
			out = append(out, id)
		}
	}

	return out
}

// mergePatches folds the declared members of a patch into whatever the
// recorder already reported, so a call that is both externally patched and
// covered by a configured patch keeps both sets rather than losing one.
func mergePatches(existing any, members []uint) []uint {
	seen := map[uint]bool{}
	merged := []uint{}

	add := func(id uint) {
		if id == 0 || seen[id] {
			return
		}

		seen[id] = true
		merged = append(merged, id)
	}

	switch v := existing.(type) {
	case []uint:
		for _, id := range v {
			add(id)
		}
	case []any:
		for _, f := range v {
			if id, ok := jsonUint(f); ok {
				add(id)
			}
		}
	}

	for _, id := range members {
		add(id)
	}

	return merged
}

func (controller *Controller) IngestCall(call *Call) {
	var (
		err        error
		group      *Group
		groupId    uint
		groupLabel string
		id         uint
		ok         bool
		populated  bool
		system     *System
		tag        *Tag
		tagId      uint
		tagLabel   string
		talkgroup  *Talkgroup
	)

	logCall := func(call *Call, level string, message string) {
		if call.apiKeyIdent != "" {
			controller.Logs.LogEvent(level, fmt.Sprintf("newcall: [%v] system=%v talkgroup=%v file=%v %v", call.apiKeyIdent, call.System, call.Talkgroup, call.AudioName, message))
		} else {
			controller.Logs.LogEvent(level, fmt.Sprintf("newcall: system=%v talkgroup=%v file=%v %v", call.System, call.Talkgroup, call.AudioName, message))
		}
	}

	logError := func(err error) {
		controller.Logs.LogEvent(LogLevelError, fmt.Sprintf("controller.ingestcall: %v", err.Error()))
	}

	// The names the upload carried, read before a plugin or the stored
	// configuration can replace them. Only used to explain a rejection.
	sent := ""
	if v, ok := call.systemLabel.(string); ok && v != "" {
		sent += fmt.Sprintf(" system %q", v)
	}
	if v, ok := call.talkgroupLabel.(string); ok && v != "" {
		sent += fmt.Sprintf(" talkgroup %q", v)
	}
	if v, ok := call.talkgroupGroup.(string); ok && v != "" {
		sent += fmt.Sprintf(" group %q", v)
	}
	if sent != "" {
		sent = " (uploaded as" + sent + ")"
	}

	// First sight of the call, before anything has been resolved about it. A
	// filter here can rewrite system or talkgroup, which is what makes routing
	// and re-tagging plugins possible, or drop it outright before any work is
	// spent on conversion and storage.
	if !controller.PluginDispatch.FilterCall(PointCallReceive, call) {
		logCall(call, LogLevelInfo, "dropped by plugin at receive")
		return
	}

	if system, ok = controller.Systems.GetSystem(call.System); ok {
		if system.Blacklists.IsBlacklisted(call.Talkgroup) {
			logCall(call, LogLevelInfo, "blacklisted")
			return
		}
		talkgroup, _ = system.Talkgroups.GetTalkgroup(call.Talkgroup)
	}

	// What the upload said this system is called, before plugins see it.
	systemLabel := ""
	if v, ok := call.systemLabel.(string); ok {
		systemLabel = v
	}

	// A plugin that is itself an ingest source knows what it is feeding in and
	// gets to say so. It can also ask for the system to be created even when
	// auto-populate is off, because requiring an operator to pre-create every
	// system by hand would make such a plugin useless as a source.
	systemLabel, createSystem := controller.PluginDispatch.ResolveSystem(call, system != nil, systemLabel)

	if system == nil && (controller.Options.AutoPopulate || createSystem) {
		populated = true

		system = NewSystem()
		system.Id = call.System

		if systemLabel != "" {
			system.Label = systemLabel
		} else {
			system.Label = fmt.Sprintf("System %v", call.System)
		}

		controller.Systems.List = append(controller.Systems.List, system)

	} else if system != nil && systemLabel != "" && systemLabel != system.Label {
		// A filter renaming a system rdio already has applies to this call's
		// payload, not to the stored configuration — a plugin does not get to
		// rewrite what an operator configured.
		call.systemLabel = systemLabel
	}

	// The same for the talkgroup, and this is the one that matters most: a
	// talkgroup with no group and no tag is filed under "Unknown" and
	// "Untagged", which is exactly the naming an ingest plugin exists to
	// supply.
	naming := pluginTalkgroupNaming{}
	if v, ok := call.talkgroupLabel.(string); ok {
		naming.Label = v
	}
	if v, ok := call.talkgroupName.(string); ok {
		naming.Name = v
	}
	if v, ok := call.talkgroupGroup.(string); ok {
		naming.Group = v
	}
	if v, ok := call.talkgroupTag.(string); ok {
		naming.Tag = v
	}

	naming = controller.PluginDispatch.ResolveTalkgroup(call, talkgroup != nil, naming)

	if naming.Label != "" {
		call.talkgroupLabel = naming.Label
	}
	if naming.Name != "" {
		call.talkgroupName = naming.Name
	}
	if naming.Group != "" {
		call.talkgroupGroup = naming.Group
	}
	if naming.Tag != "" {
		call.talkgroupTag = naming.Tag
	}

	if controller.Options.AutoPopulate || naming.Create || (system != nil && system.AutoPopulate) {
		if system != nil && talkgroup == nil {
			populated = true

			if groupLabel = naming.Group; groupLabel == "" {
				groupLabel = "Unknown"
			}

			if tagLabel = naming.Tag; tagLabel == "" {
				tagLabel = "Untagged"
			}

			if group, ok = controller.Groups.GetGroup(groupLabel); !ok {
				group = &Group{Label: groupLabel}

				controller.Groups.List = append(controller.Groups.List, group)

				if err = controller.Groups.Write(controller.Database); err != nil {
					logError(err)
					return
				}

				if err = controller.Groups.Read(controller.Database); err != nil {
					logError(err)
					return
				}

				if group, ok = controller.Groups.GetGroup(groupLabel); !ok {
					logError(fmt.Errorf("unable to get group %s", groupLabel))
					return
				}
			}

			switch v := group.Id.(type) {
			case uint:
				groupId = v
			default:
				logError(fmt.Errorf("unable to get group id for group %s", groupLabel))
				return
			}

			if tag, ok = controller.Tags.GetTag(tagLabel); !ok {
				tag = &Tag{Label: tagLabel}

				controller.Tags.List = append(controller.Tags.List, tag)

				if err = controller.Tags.Write(controller.Database); err != nil {
					logError(err)
					return
				}

				if err = controller.Tags.Read(controller.Database); err != nil {
					logError(err)
					return
				}

				if tag, ok = controller.Tags.GetTag(tagLabel); !ok {
					logError(fmt.Errorf("unable to get tag %s", tagLabel))
					return
				}
			}

			switch v := tag.Id.(type) {
			case uint:
				tagId = v
			default:
				logError(fmt.Errorf("unable to get tag id for tag %s", tagLabel))
				return
			}

			talkgroup = &Talkgroup{
				GroupId: groupId,
				Id:      call.Talkgroup,
				Label:   fmt.Sprintf("%d", call.Talkgroup),
				TagId:   tagId,
			}

			system.Talkgroups.List = append(system.Talkgroups.List, talkgroup)
		}

		switch v := call.talkgroupLabel.(type) {
		case string:
			if talkgroup.Label != v {
				populated = true
				talkgroup.Label = v
			}
		}

		switch v := call.talkgroupName.(type) {
		case string:
			if talkgroup.Name != v {
				populated = true
				talkgroup.Name = v
			}
		default:
			if len(talkgroup.Name) == 0 {
				populated = true
				talkgroup.Name = talkgroup.Label
			}
		}

		switch v := call.units.(type) {
		case *Units:
			// Or-ed in, not assigned. Assigning threw away everything
			// decided above: a call that created a talkgroup while carrying
			// only units already known set this back to false, so the new
			// talkgroup was never written or sent to listeners and was gone
			// at the next restart.
			if v != nil && system.Units.Merge(v) {
				populated = true
			}
		}
	}

	if populated {
		if err = controller.Systems.Write(controller.Database); err != nil {
			logError(err)
			return
		}

		if err = controller.Systems.Read(controller.Database); err != nil {
			logError(err)
			return
		}

		controller.EmitConfig()
	}

	if system == nil || talkgroup == nil {
		// What the uploader called them, when it said. A forwarding rdio sends
		// the labels from its own configuration beside the numbers, so a
		// number that does not match here can be told apart: labels that
		// belong to the number mean the sender really holds the call under
		// it, and labels that belong to another system mean the number was
		// changed, or mixed with another call's, on the way.
		logCall(call, LogLevelWarn, "no matching system/talkgroup"+sent)
		return
	}

	// The call is now fully resolved — system, talkgroup, group and tag all
	// known. This is where a plugin decides whether it belongs here at all,
	// which is the natural place for anything acting on what the call is rather
	// than on how it sounds.
	if !controller.PluginDispatch.FilterCall(PointCallAccept, call) {
		logCall(call, LogLevelInfo, "dropped by plugin at accept")
		return
	}

	// A patch makes several talkgroups one conversation, so the transmission
	// arrives once per member and only one copy should be kept. Refiling every
	// copy onto the patch's primary is what lets the ordinary duplicate check
	// collapse them — the second copy is now a duplicate of the first in the
	// plainest sense. Listing the members as patches is what puts the survivor
	// on the livefeed of anyone holding any member talkgroup, flags it on the
	// LCD, and carries it downstream, exactly as a recorder-reported patch does.
	patched := false

	// How far apart this patch's recorders may stamp one transmission, kept
	// for the downstream forward below, which has to outwait it.
	patchDelay := uint(0)

	// Kept from before the refile below, so a copy that turns out to be a
	// duplicate can still say which talkgroup carried it.
	arrivedOn := call.Talkgroup

	// The call keeps its own talkgroup and naming — a patch never refiles by
	// decree, so there is nothing to rename here. See applyPatch.
	if patch, ok := controller.Patches.GetPatch(call.System, call.Talkgroup); ok {
		patched = applyPatch(patch, call)
		patchDelay = patch.Delay
	}

	// Patch collapsing is not duplicate detection — one is "this conversation
	// reached me several ways", the other "this recording reached me twice" —
	// so it neither uses the duplicate window nor obeys the switch that turns
	// duplicate detection off. It answers only for the patch's other
	// talkgroups; what a talkgroup does on its own is still the duplicate
	// check's business, and is asked below.
	collapsed := false

	if patched {
		patch, _ := controller.Patches.GetPatch(call.System, arrivedOn)

		if id, storedOn, found := controller.Calls.GetPatchDuplicate(call, patch.Talkgroups, patch.Delay, controller.Database); found {
			collapsed = true

			if !controller.PluginDispatch.KeepDuplicate(call) {
				// The copy is dropped, but the talkgroup it arrived on is not:
				// it joins the stored call, which is the whole record of which
				// channels carried this transmission.
				joined := true

				if err := controller.Calls.AddPatch(id, arrivedOn, controller.Database); err != nil {
					logError(err)
					joined = false
				}

				// A copy really arrived on a more important home than the one
				// the call sits on: the call moves up. This is the only way a
				// call ever lands on the primary or secondary — a genuine
				// receipt, never the patch's say-so.
				if patch.homeRank(arrivedOn) > patch.homeRank(storedOn) {
					if err := controller.Calls.PromoteCall(id, arrivedOn, controller.Database); err != nil {
						logError(err)
					} else {
						logCall(call, LogLevelInfo, fmt.Sprintf("patched call promoted to talkgroup %v", arrivedOn))
					}
				}

				// Listeners were sent this call before its siblings existed,
				// so what they are showing is a moment out of date: it now
				// names a talkgroup it did not name then, and may have moved
				// to another one. Without this the patch only ever appears in
				// search, where the record is read fresh.
				if joined {
					controller.EmitPatchUpdateToClients(id)
				}

				logCall(call, LogLevelInfo, fmt.Sprintf("patched call already received, adding talkgroup %v", arrivedOn))

				return
			}

			logCall(call, LogLevelInfo, "duplicate kept by plugin")
		}
	}

	// Auto detection: the same radio on two talkgroups of one system at the
	// same moment is a patch nobody declared. It only answers for talkgroups
	// no configured patch covers — a declared patch knows its members, its
	// ranking and its recorders' spread, and wins on both sides of the match.
	// The first copy to arrive keeps the call; there is no ranking to promote
	// by. See GetAutoPatchDuplicate.
	autoPatchable := false

	if !patched && controller.Options.AutoDetectPatches {
		if source, ok := callIdAsUint(call.Source); ok && source > 0 {
			autoPatchable = true

			configured := func(talkgroup uint) bool {
				_, ok := controller.Patches.GetPatch(call.System, talkgroup)
				return ok
			}

			if id, storedOn, found := controller.Calls.GetAutoPatchDuplicate(call, controller.Options.DuplicateDetectionTimeFrame, configured, controller.Database); found {
				collapsed = true

				if !controller.PluginDispatch.KeepDuplicate(call) {
					if err := controller.Calls.AddPatch(id, arrivedOn, controller.Database); err != nil {
						logError(err)
					} else {
						// See the configured patch above: listeners already
						// hold the first copy, without this talkgroup on it.
						controller.EmitPatchUpdateToClients(id)
					}

					logCall(call, LogLevelInfo, fmt.Sprintf("patch detected with talkgroup %v (same radio id %v), adding talkgroup %v", storedOn, source, arrivedOn))

					return
				}

				logCall(call, LogLevelInfo, "duplicate kept by plugin")
			}
		}
	}

	// Runs for a patched talkgroup as well as an ordinary one. A patch says
	// what to do with the same transmission arriving on its other members; it
	// says nothing about one talkgroup delivering the same recording twice,
	// and skipping this for patched calls left those talkgroups with no
	// duplicate protection at all.
	if !collapsed && !controller.Options.DisableDuplicateDetection {
		if controller.Calls.CheckDuplicate(call, controller.Options.DuplicateDetectionTimeFrame, controller.Database) {
			// Core has decided to reject. A plugin may overrule that, which is
			// what makes a smarter duplicate rule possible without replacing the
			// built-in one — but it has to say so explicitly, so a plugin that
			// merely observes this point cannot accidentally disable duplicate
			// detection for the whole server.
			if !controller.PluginDispatch.KeepDuplicate(call) {
				logCall(call, LogLevelWarn, "duplicate call rejected")

				return
			}

			logCall(call, LogLevelInfo, "duplicate kept by plugin")
		}
	}

	// A manually patched call curates its own received list — the home is in
	// it on purpose, as the record that the home really received a copy, and
	// displays already skip the call's own talkgroup. Externally reported
	// lists are reduced to what they actually say: the other talkgroups this
	// transmission went over. See the function comment for why a list naming
	// only the call's own talkgroup becomes no patch.
	if !patched {
		call.Patches = normalizeReportedPatches(call.Patches, call.Talkgroup)
	} else {
		call.Patches = mergePatches(call.Patches, nil)
	}

	// A plugin may take over conversion entirely — a different encoder, a
	// different bitrate policy, or none at all. When none does, the built-in
	// ffmpeg path runs exactly as before.
	if handled, err := controller.PluginDispatch.ConvertCall(call); handled {
		if err != nil {
			// Override is the one verb with no fallback: the plugin asked to own
			// this and failed, so the call goes on with whatever audio it had
			// rather than being lost.
			controller.Logs.LogEvent(LogLevelWarn, fmt.Sprintf("plugin conversion failed, storing unconverted: %v", err))
		}
	} else if err := controller.FFMpeg.Convert(call, controller.Systems, controller.Tags, controller.Options.AudioConversion); err != nil {
		controller.Logs.LogEvent(LogLevelWarn, err.Error())
	}

	// Last chance before the call is written. Audio travels with it here, so
	// this is where processing that must be persisted belongs — normalisation,
	// noise reduction, trimming — as well as the final opportunity to drop.
	if !controller.PluginDispatch.FilterCall(PointCallStore, call) {
		logCall(call, LogLevelInfo, "dropped by plugin at store")
		return
	}

	if id, err = controller.Calls.WriteCall(call, controller.Database); err == nil {
		call.Id = id
		call.systemLabel = system.Label
		call.talkgroupLabel = talkgroup.Label
		call.talkgroupName = talkgroup.Name

		if group == nil {
			if group, ok = controller.Groups.GetGroup(talkgroup.GroupId); ok {
				call.talkgroupGroup = group.Label
			}
		}

		if tag == nil {
			if tag, ok = controller.Tags.GetTag(talkgroup.TagId); ok {
				call.talkgroupTag = tag.Label
			}
		}

		logCall(call, LogLevelInfo, "success")

		// Fire downstream forwarding immediately — Delayer below only holds
		// the local listener emit. Forwarding before the delay means
		// downstreams receive calls at near-real-time, which matters for
		// plugin protocols that push a follow-up (a transcript, say) and would
		// otherwise race their own call upload.
		//
		// A patched call is the exception, and waits for its siblings. There
		// is only one chance to tell a downstream about a call — it is an
		// upload, not a record the upstream can revise — so forwarding at
		// once sends a call that names a single talkgroup and sits on
		// whichever one happened to arrive first. The downstream then shows
		// the transmission unpatched, on the wrong talkgroup, with no way to
		// learn better.
		//
		// With auto detection on, any call carrying a radio id may yet turn
		// out to be patched, so those wait too — for the same window the
		// detection matches within.
		if patched {
			controller.forwardPatchedDownstream(call, time.Duration(patchDelay)*time.Second)
		} else if autoPatchable {
			controller.forwardPatchedDownstream(call, time.Duration(controller.Options.DuplicateDetectionTimeFrame)*time.Millisecond)
		} else {
			controller.EmitCallToDownstreams(call)
		}

		// Now that the call has an id, plugins can key their own tables to it.
		// This is the hook most plugins actually want, and it is where anything
		// that enriches a call — transcription included — now happens.
		controller.PluginDispatch.Notify(PointCallStored, pluginCallValue(call, false))

		controller.Delayer.Delay(call)

	} else {
		logError(err)
	}
}

func (controller *Controller) LogClientsCount() {
	// Counted the same way as the number sent to clients, which excludes display
	// surfaces. This used to report every connection, so an operator with an
	// overlay open read a listener count one higher than every listener was
	// being shown — and had no way to tell which number was wrong.
	listeners := controller.Clients.CountListeners()

	if total := controller.Clients.Count(); total != listeners {
		controller.Logs.LogEvent(LogLevelInfo, fmt.Sprintf(
			"listeners count is %v (%v connections, %v display)", listeners, total, total-listeners,
		))
		return
	}

	controller.Logs.LogEvent(LogLevelInfo, fmt.Sprintf("listeners count is %v", listeners))
}

func (controller *Controller) ProcessMessage(client *Client, message *Message) error {
	if message.Command == MessageCommandVersion {
		controller.ProcessMessageCommandVersion(client)

	} else if controller.Accesses.IsRestricted() && client.Access.Systems == nil && message.Command != MessageCommandPin {
		client.enqueue(&Message{Command: MessageCommandPin})

	} else if message.Command == MessageCommandCall {
		if err := controller.ProcessMessageCommandCall(client, message); err != nil {
			return err
		}

	} else if message.Command == MessageCommandOverlay {
		controller.ProcessMessageCommandOverlay(client, message)

	} else if message.Command == MessageCommandConfig {
		controller.scopeClient(client)
		client.SendConfig(controller.Groups, controller.Options, controller.Systems, controller.Tags)

	} else if message.Command == MessageCommandListCall {
		if err := controller.ProcessMessageCommandListCall(client, message); err != nil {
			return err
		}

	} else if message.Command == MessageCommandLivefeedMap {
		controller.ProcessMessageCommandLivefeedMap(client, message)

	} else if message.Command == MessageCommandPin {
		if err := controller.ProcessMessageCommandPin(client, message); err != nil {
			return err
		}

	} else {
		// Anything core doesn't recognise is offered to the plugins. Without
		// this the chain silently swallowed unknown commands, which is what
		// lets a plugin add its own protocol messages over the connection the
		// client already has open.
		controller.ProcessMessageCommandPlugin(client, message)
	}

	return nil
}

// ProcessMessageCommandPlugin routes an unrecognised websocket command to
// whichever plugin claimed it. Unclaimed commands are ignored, exactly as they
// were before plugins existed.
func (controller *Controller) ProcessMessageCommandPlugin(client *Client, message *Message) {
	command, ok := message.Command.(string)
	if !ok {
		return
	}

	for _, plugin := range controller.Plugins.Enabled() {
		if plugin.runtime == nil || !plugin.runtime.HasWsHandler(command) {
			continue
		}
		plugin.runtime.DispatchWs(client, command, message.Payload)
		return
	}
}

func (controller *Controller) ProcessMessageCommandCall(client *Client, message *Message) error {
	var (
		call *Call
		err  error
		i    int
		id   uint
	)

	switch v := message.Payload.(type) {
	case float64:
		id = uint(v)
	case string:
		if i, err = strconv.Atoi(v); err == nil {
			id = uint(i)
		} else {
			return err
		}
	}

	if call, err = controller.Calls.GetCall(id, controller.Database); err != nil {
		if err == sql.ErrNoRows {
			// Share-link to a call that's been purged (retention) or never
			// existed. Logged so operators can confirm "the link doesn't
			// work" is a missing-call situation rather than a delivery bug.
			// Throttled per-IP: bots crawling dead share links would otherwise
			// flood the logs table (every LogEvent is a DB insert).
			if controller.calLogThrottle.Allow(client.GetRemoteAddr()) {
				controller.Logs.LogEvent(LogLevelInfo, fmt.Sprintf("CAL request: call id=%v not found (ip=%s ident=%s flag=%s)", id, client.GetRemoteAddr(), client.Access.Ident, message.Flag))
			}
			return nil
		}
		return err
	}

	if controller.Accesses.IsRestricted() && !client.Access.HasAccess(call) {
		// Restricted server: the requester's access code doesn't cover this
		// call's system/talkgroup. Previously silent — logged so a shared
		// link landing on a viewer who can't actually see the call shows up
		// in the server log instead of producing a blank UI. Throttled per-IP
		// for the same flood reason as the not-found case above.
		if controller.calLogThrottle.Allow(client.GetRemoteAddr()) {
			controller.Logs.LogEvent(LogLevelInfo, fmt.Sprintf("CAL request: call id=%v denied (ip=%s ident=%s system=%v talkgroup=%v flag=%s)", id, client.GetRemoteAddr(), client.Access.Ident, call.System, call.Talkgroup, message.Flag))
		}
		return nil
	}

	// Fill in any plugin-contributed fields before serving the call. This is
	// the replay path, where a plugin's value has almost certainly been
	// computed by now even if it wasn't ready when the call was first emitted.
	controller.ApplyPluginFields(call)

	// The row survived but the audio may not have: a retention plugin can blank
	// the column and keep the bytes elsewhere. Only asked when the blob is
	// actually empty, so an install storing audio normally never gets here.
	controller.PluginDispatch.ProvideCallAudio(call)

	client.enqueue(&Message{Command: MessageCommandCall, Payload: call, Flag: message.Flag})

	return nil
}

func (controller *Controller) ProcessMessageCommandListCall(client *Client, message *Message) error {
	switch v := message.Payload.(type) {
	case map[string]any:
		searchOptions := CallsSearchOptions{searchPatchedTalkgroups: controller.Options.SearchPatchedTalkgroups}
		searchOptions.fromMap(v)

		// A plugin may narrow what this client is allowed to ask for. A veto
		// returns an empty result rather than an error, because a search that a
		// plugin decided not to answer is not a failure of the request.
		if !controller.PluginDispatch.FilterSearch(&searchOptions, client) {
			// With the options echoed back, as every other answer has them.
			// Left out they serialise as null, which the Android app cannot
			// decode into its options object — it drops the connection and
			// reconnects into the same answer.
			client.enqueue(&Message{Command: MessageCommandListCall, Payload: &CallsSearchResults{
				Count:   0,
				Options: &searchOptions,
				Results: []CallsSearchResult{},
			}})
			return nil
		}

		if searchResults, err := controller.Calls.Search(&searchOptions, client); err == nil {
			client.enqueue(&Message{Command: MessageCommandListCall, Payload: searchResults})
		} else {
			return fmt.Errorf("controller.processmessage.commandlistcall: %v", err)
		}
	}
	return nil
}

func (controller *Controller) ProcessMessageCommandLivefeedMap(client *Client, message *Message) {
	client.Livefeed.FromMap(message.Payload)
	client.enqueue(&Message{Command: MessageCommandLivefeedMap, Payload: !client.Livefeed.IsAllOff()})
}

func (controller *Controller) ProcessMessageCommandPin(client *Client, message *Message) error {
	const maxAuthCount = 5

	switch v := message.Payload.(type) {
	case string:
		b, err := base64.StdEncoding.DecodeString(v)
		if err != nil {
			return fmt.Errorf("controller.processmessage.commandpin: %v", err)
		}

		client.AuthCount++
		if client.AuthCount > maxAuthCount {
			client.enqueue(&Message{Command: MessageCommandPin})
			return nil
		}

		if controller.Accesses.IsRestricted() {
			code := string(b)

			// The local table answers first; a plugin may then vouch for a code
			// rdio has never seen, or refuse one it has. Passing the local
			// result in rather than replacing the lookup means adding an auth
			// plugin never invalidates the accounts already configured.
			found, _ := controller.Accesses.GetAccess(code)

			// Every refusal below leaves the connection holding no access at
			// all, including one it was granted earlier.
			//
			// The grant used to be attached to the connection first and
			// checked afterwards, and the gate in ProcessMessage only asks
			// whether one is attached. So an expired code, a code over its
			// connection limit and a locked-out code were all answered with a
			// refusal the client was free to ignore: ask for the config next
			// and it arrived, with the live feed, search and audio behind it.
			// And a code deleted by the admin kept working for whoever was
			// already connected with it, because failing the fresh prompt
			// took nothing away.
			refuse := func(command string) error {
				client.Access = &Access{}
				client.enqueue(&Message{Command: command})
				return nil
			}

			access, allowed := controller.PluginDispatch.CheckAccess(code, client.GetRemoteAddr(), found)
			if !allowed {
				controller.Logs.LogEvent(LogLevelWarn, fmt.Sprintf("invalid access code %s for ip %s", code, client.GetRemoteAddr()))
				return refuse(MessageCommandPin)
			}

			// Re-scope now the client has a real identity: the grant it just
			// authenticated with is a different question from what that grant
			// should be allowed to see.
			granted := controller.PluginDispatch.ScopeAccess(access, client.GetRemoteAddr(), true)

			if client.AuthCount == maxAuthCount {
				controller.Logs.LogEvent(LogLevelWarn, fmt.Sprintf("locked access for ident %s locked", granted.Ident))
				return refuse(MessageCommandPin)
			}

			if granted.HasExpired() {
				controller.Logs.LogEvent(LogLevelWarn, fmt.Sprintf("expired access for ident %s", granted.Ident))
				return refuse(MessageCommandExpired)
			}

			// How many others are connected on this code, not counting the
			// one asking. Counting it made the limit mean two things: a new
			// connection was not on the list yet, so a limit of one admitted
			// two; a seated connection answering a fresh prompt was, so after
			// any config change every listener at the limit found itself over
			// it and all of them were refused together.
			switch v := granted.Limit.(type) {
			case uint:
				if controller.Clients.OthersOnAccess(client, granted) >= int(v) {
					controller.Logs.LogEvent(LogLevelWarn, fmt.Sprintf("too many concurrent connections for ident %s, limit is %d", granted.Ident, granted.Limit))
					return refuse(MessageCommandMax)
				}
			}

			client.Access = granted
		}

		client.AuthCount = 0

		controller.scopeClient(client)
		client.SendConfig(controller.Groups, controller.Options, controller.Systems, controller.Tags)
	}

	return nil
}

// scopeClient settles what this listener may see, immediately before the config
// that answers that question is built.
//
// It has to run here rather than when the client registers, because
// registration happens only once the first config has already been sent — a
// plugin narrowing the scope there would be overruled by the payload the client
// already had. Running it before every config also means a plugin can widen or
// narrow a session later without the client reconnecting.
//
// Applies on an unrestricted server too, where there is no credential to check
// but there is still a question of what this particular listener should see.
func (controller *Controller) scopeClient(client *Client) {
	if client == nil || client.Access == nil {
		return
	}

	client.Access = controller.PluginDispatch.ScopeAccess(
		client.Access, client.GetRemoteAddr(), controller.Accesses.IsRestricted(),
	)
}

// ProcessMessageCommandOverlay records that a client is a display surface, not a
// listener, so the listener count reflects people rather than screens.
//
// Declared by the client instead of inferred from its URL. The built-in overlay
// could be recognised by its path; a plugin that owns its own path cannot be,
// and asking the server to keep a list of paths that are really overlays would
// put knowledge of a plugin back into core.
//
// Idempotent, and the count is only rebroadcast when the flag actually changes —
// a client re-declaring on every reconnect must not make the count flicker for
// everyone else.
func (controller *Controller) ProcessMessageCommandOverlay(client *Client, message *Message) {
	overlay := true

	// Absent payload means "yes"; anything explicit is honoured, so a client can
	// also take the flag back off without reconnecting.
	switch v := message.Payload.(type) {
	case bool:
		overlay = v
	case float64:
		overlay = v != 0
	case string:
		overlay = v == "true" || v == "1"
	}

	if client.Overlay == overlay {
		return
	}

	client.Overlay = overlay

	if controller.Options.ShowListenersCount {
		controller.Clients.EmitListenersCount()
	}
}

func (controller *Controller) ProcessMessageCommandVersion(client *Client) {
	p := map[string]string{"version": Version}

	if len(controller.Options.Branding) > 0 {
		p["branding"] = controller.Options.Branding
	}

	if len(controller.Options.Email) > 0 {
		p["email"] = controller.Options.Email
	}

	client.enqueue(&Message{Command: MessageCommandVersion, Payload: p})
}

func (controller *Controller) Start() error {
	var err error

	if controller.running {
		return errors.New("controller already running")
	} else {
		controller.running = true
	}

	controller.Logs.LogEvent(LogLevelWarn, "server started")

	if len(controller.Config.BaseDir) > 0 {
		log.Printf("base folder is %s\n", controller.Config.BaseDir)
	}

	// Report a missing ffmpeg here, next to the boot banner, rather than only
	// on the first call that wanted converting. That lazy warning fires once
	// per process at an arbitrary moment, so an admin who wasn't watching the
	// log right then never learned why their audio was never converted.
	if !controller.FFMpeg.Available() {
		controller.Logs.LogEvent(LogLevelWarn, controller.FFMpeg.UnavailableMessage())
	}

	if err = controller.Accesses.Read(controller.Database); err != nil {
		return err
	}
	if err = controller.Apikeys.Read(controller.Database); err != nil {
		return err
	}
	if err = controller.Dirwatches.Read(controller.Database); err != nil {
		return err
	}
	if err = controller.Patches.Read(controller.Database); err != nil {
		return err
	}

	if err = controller.Downstreams.Read(controller.Database); err != nil {
		return err
	}
	if err = controller.Groups.Read(controller.Database); err != nil {
		return err
	}
	if err = controller.Options.Read(controller.Database); err != nil {
		return err
	}
	if err = controller.Systems.Read(controller.Database); err != nil {
		return err
	}
	if err = controller.Tags.Read(controller.Database); err != nil {
		return err
	}

	// Plugins load after everything they can reach is already populated, so a
	// startup handler sees a fully-configured controller. A failure to read the
	// registry is non-fatal: a broken plugin directory must not stop the server
	// from serving calls.
	if err = controller.Plugins.Read(controller.Database, controller.Config); err != nil {
		controller.Logs.LogEvent(LogLevelError, fmt.Sprintf("plugins read: %v", err))
	} else {
		// Reinstate features that used to ship in the server and have since
		// moved to a plugin. Runs before Start, and the registry is re-read
		// afterwards, so anything fetched here comes up in this same boot
		// rather than needing a second restart.
		controller.RestoreLegacyPlugins()

		if err = controller.Plugins.Read(controller.Database, controller.Config); err != nil {
			controller.Logs.LogEvent(LogLevelError, fmt.Sprintf("plugins reread: %v", err))
		} else if err = controller.Plugins.Start(controller); err != nil {
			controller.Logs.LogEvent(LogLevelError, fmt.Sprintf("plugins start: %v", err))
		} else {
			// Everything is up. Plugins that compose with each other wire up
			// here rather than in their own startup handler, where the answer to
			// "what else is running" depends on load order.
			controller.PluginDispatch.Notify(PointPluginsReady, map[string]any{
				"count": len(controller.Plugins.Enabled()),
			})
		}
	}

	if err = controller.Admin.Start(); err != nil {
		return err
	}
	if err = controller.Scheduler.Start(); err != nil {
		return err
	}

	// Start emit dispatchers BEFORE Delayer.Start() so any catchup emits
	// from rdioScannerDelayed get drained immediately rather than piling
	// into the channel buffer with no consumer.
	go func() {
		for call := range controller.clientEmitQueue {
			controller.dispatchToClients(call)
		}
	}()
	go func() {
		for call := range controller.downstreamEmitQueue {
			controller.Downstreams.Send(controller, call)
		}
	}()

	if err = controller.Delayer.Start(); err != nil {
		// Delayer restore failure is non-fatal — log and continue. Any
		// orphaned rows in rdioScannerDelayed will retry on next boot.
		controller.Logs.LogEvent(LogLevelError, fmt.Sprintf("delayer start: %v", err))
	}

	// Warm the unrestricted CFG cache so the very first client connect
	// doesn't pay the build cost.
	go controller.getUnrestrictedConfigCache()

	// Warm the stats cache so the first /api/admin/stats doesn't run
	// the heavy aggregations on a cold table.
	go controller.Stats.cachedBuild(controller.Database)

	go func() {
		c := make(chan os.Signal, 8)
		// SIGTERM as well as interrupt: Docker, systemd and most supervisors
		// stop a process with SIGTERM, so listening only for interrupt meant a
		// container was always killed without running Terminate — no plugin
		// shutdown, and the database closed by the process dying rather than
		// by us.
		signal.Notify(c, os.Interrupt, syscall.SIGTERM)

		// Keep receiving rather than handling one signal and blocking in
		// Terminate. Registering for a signal takes away the runtime's
		// default kill behaviour, so a second Ctrl+C only means anything if
		// something is still listening for it; Terminate gets its own
		// goroutine so this loop stays free to pick that second one up.
		for range c {
			go controller.Terminate()
		}
	}()

	go func() {
		for {
			call := <-controller.Ingest
			controller.IngestCall(call)
		}
	}()

	// Rebuild anything the calls table is missing, in the background.
	//
	// Not during NewDatabase: a CONCURRENTLY build on a large table takes
	// minutes, and the boot would sit there not serving while it ran. The
	// warning printed back there says what is wrong immediately; this puts it
	// right without holding anything up.
	go controller.Database.ReconcileSchema()

	// Keep the unscoped search metadata (dateStart/dateStop/count) warm so the
	// first user hit never waits on a cold count(*) over the whole table.
	go func() {
		controller.Calls.WarmSearchMeta(controller.Database)

		// Re-warmed a little before the cache expires, rather than every ten
		// seconds. The warm runs a count(*) over the whole table, so at the
		// old interval a large database spent a good part of every minute
		// counting its own rows for a number nobody had asked for.
		ticker := time.NewTicker(callsSearchMetaTTL - 15*time.Second)
		defer ticker.Stop()
		for range ticker.C {
			controller.Calls.WarmSearchMeta(controller.Database)
		}
	}()

	// Sample the listener count once a minute for the stats charts. The count
	// is read before the insert so the Clients lock is never held across a
	// database call. No stop channel: Terminate exits the process, same as
	// every other background goroutine here.
	go func() {
		sample := func() {
			if err := controller.Listeners.Sample(controller.Database, controller.Clients.CountListeners()); err != nil {
				controller.Logs.LogEvent(LogLevelError, err.Error())
			}
		}
		sample()
		ticker := time.NewTicker(listenerSampleInterval)
		defer ticker.Stop()
		for range ticker.C {
			sample()
		}
	}()

	go func() {
		const (
			minTimeout = 3
			maxTimeout = 15
		)

		var (
			timeout time.Duration = minTimeout
			timer   *time.Timer
		)

		doClientsCount := func() {
			if timer != nil {
				timer.Stop()

				timeout++
				if timeout > maxTimeout {
					timeout = maxTimeout
				}
			}

			timer = time.AfterFunc(timeout*time.Second, func() {
				timer = nil
				timeout = minTimeout

				controller.LogClientsCount()

				if controller.Options.ShowListenersCount {
					controller.Clients.EmitListenersCount()
				}
			})
		}

		for {
			select {
			case client := <-controller.Register:
				controller.Clients.Add(client)
				controller.PluginDispatch.NotifyClient(PointClientConnect, client)
				doClientsCount()

			case client := <-controller.Unregister:
				controller.Clients.Remove(client)
				controller.PluginDispatch.NotifyClient(PointClientDisconnect, client)
				doClientsCount()
			}
		}
	}()

	controller.Dirwatches.Start(controller)

	return nil
}

// terminateTimeout bounds how long a shutdown waits for cleanup.
//
// The known offender is plugin shutdown. PluginRuntime.Stop allows a runtime
// up to 5s to run its shutdown handlers and another 5s to stop its event
// loop, and Plugins.Stop walks the plugins one at a time — so a few loaded
// plugins can hold the process for tens of seconds. That only bites once the
// server has been up long enough for plugins to be running, which is why
// stopping it seconds after startup always felt fine.
//
// The bound is deliberately on the whole of cleanup rather than on any one
// step: whatever blocks next gets the same treatment without anyone having to
// predict it first.
const terminateTimeout = 5 * time.Second

// terminating makes a second signal mean "now", so an operator who sees a
// stop take longer than expected can press Ctrl+C again and get out.
var terminating atomic.Bool

func (controller *Controller) Terminate() {
	if !terminating.CompareAndSwap(false, true) {
		log.Println("second signal received, exiting immediately")
		os.Exit(1)
	}

	controller.shutdown()

	log.Println("terminated")

	os.Exit(0)
}

// Restart shuts the server down cleanly and re-executes it.
//
// It goes through the same bounded cleanup a Ctrl+C does, rather than
// re-executing straight away: on Unix restartSelf is syscall.Exec, which
// replaces the process image on the spot. Plugins would never get their
// shutdown handlers and the database would be dropped mid-connection —
// invisible most of the time, and data a plugin meant to flush the rest of
// it.
//
// Never returns: the process is either replaced or exits.
// Restart re-executes the server, optionally at a caller-supplied path.
//
// The path matters more than it looks. An update applies by renaming the
// running binary to <exe>.old and the download into its place, and on Linux
// os.Executable() reads /proc/self/exe, which follows the *inode* — so after
// that rename it reports <exe>.old, and re-execing it faithfully brings the
// old version back up. Same PID, same banner, no error: an update that looks
// like it worked and did nothing. So the update path passes the name it
// captured before the swap, and only a plain restart resolves its own.
func (controller *Controller) Restart(target ...string) {
	if !terminating.CompareAndSwap(false, true) {
		log.Println("already shutting down; ignoring the restart request")
		return
	}

	var (
		exe string
		err error
	)

	if len(target) > 0 && target[0] != "" {
		exe = target[0]
	} else if exe, err = os.Executable(); err != nil {
		// Nothing to re-exec. Better to stop than to carry on in a state the
		// operator has already been told is restarting; a supervisor brings it
		// back, and one without a supervisor sees the reason in the log.
		log.Printf("restart: cannot find my own executable (%v); exiting instead", err)
		controller.shutdown()
		os.Exit(1)
	}

	exe = restartTarget(exe)

	controller.shutdown()

	log.Printf("restarting into %s", exe)

	restartSelf(exe)
}

// restartTarget picks the binary to come back up as.
//
// Ordinarily that is the path handed in. The exception is a process already
// living on <exe>.old — the state the bug above used to leave behind — where
// the real binary is sitting next to it under the un-suffixed name. Preferring
// the sibling is what lets such a process climb out at its next restart
// instead of re-execing the old version forever.
func restartTarget(exe string) string {
	const suffix = ".old"

	if !strings.HasSuffix(exe, suffix) {
		return exe
	}

	sibling := strings.TrimSuffix(exe, suffix)

	if info, err := os.Stat(sibling); err == nil && !info.IsDir() {
		log.Printf("restart: running from %s; coming back up as %s instead", exe, sibling)

		return sibling
	}

	return exe
}

// shutdown runs the bounded cleanup and reports what it was doing if the
// deadline beat it.
func (controller *Controller) shutdown() {
	var phase atomic.Value
	phase.Store("starting")

	if !runWithTimeout(func() { controller.terminateWork(&phase) }, terminateTimeout) {
		log.Printf("shutdown gave up after %s while %v; continuing anyway", terminateTimeout, phase.Load())
	}
}

// terminateWork is the cleanup itself, separated from the exit so it can be
// bounded (and tested) without taking the process down.
//
// Each step records what it is about to do, so if the deadline fires the last
// recorded phase names the step that hung — otherwise a stuck shutdown tells
// you only that it was stuck, and whoever debugs it next starts from nothing.
func (controller *Controller) terminateWork(phase *atomic.Value) {
	phase.Store("stopping directory watchers")
	controller.Dirwatches.Stop()

	// Stop plugins before closing the database — a shutdown handler that wants
	// to flush state needs its tables to still be reachable.
	phase.Store("stopping plugins")
	controller.Plugins.Stop(controller)

	phase.Store("closing the database")
	if err := controller.Database.Sql.Close(); err != nil {
		log.Println(err)
	}

	phase.Store("done")
}

// runWithTimeout reports whether work finished within the timeout. Work that
// overruns is abandoned, not cancelled — the caller is on its way out.
func runWithTimeout(work func(), timeout time.Duration) bool {
	done := make(chan struct{})

	go func() {
		defer close(done)
		work()
	}()

	select {
	case <-done:
		return true
	case <-time.After(timeout):
		return false
	}
}
