// Copyright (C) 2019-2024 Chrystian Huot <chrystian.huot@saubeo.solutions>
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
	"testing"
	"time"
)

func patchListener(controller *Controller, talkgroups ...uint) *Client {
	listener := &Client{Access: &Access{}, Livefeed: NewLivefeed(), Send: make(chan *Message, 16)}
	listener.Livefeed.Matrix[1] = map[uint]bool{100: false, 200: false, 300: false}

	for _, talkgroup := range talkgroups {
		listener.Livefeed.Matrix[1][talkgroup] = true
	}

	controller.Clients.Add(listener)

	return listener
}

// drainEmits runs what the client emit dispatcher would.
func drainEmits(controller *Controller) {
	for len(controller.clientEmitQueue) > 0 {
		controller.dispatchToClients(<-controller.clientEmitQueue)
	}
}

// callsSent empties a listener's send buffer and returns the calls in it.
func callsSent(t *testing.T, listener *Client) (calls []*Call) {
	t.Helper()

	for len(listener.Send) > 0 {
		if message := <-listener.Send; message.Command == MessageCommandCall {
			call, ok := message.Payload.(*Call)
			if !ok {
				t.Fatalf("call payload is %T", message.Payload)
			}
			calls = append(calls, call)
		}
	}

	return calls
}

// A patched transmission plays for anyone holding any of its talkgroups, not
// only the one whose copy landed first, and plays once.
func TestPatchedCallReachesListenersOfEveryTalkgroup(t *testing.T) {
	for _, configured := range []bool{false, true} {
		name := "auto detected"
		if configured {
			name = "configured"
		}

		t.Run(name, func(t *testing.T) {
			db := newTestDatabase(t)
			defer db.Sql.Close()

			controller := newAutoPatchController(t, db)
			controller.Options.AutoDetectPatches = !configured
			if configured {
				patch := &Patch{SystemId: 1, TalkgroupId: 100, Talkgroups: []uint{100, 200, 300}}
				patch.normalize()
				controller.Patches.List = []*Patch{patch}
			}

			main := patchListener(controller, 200)
			patched := patchListener(controller, 100, 300)
			both := patchListener(controller, 200, 300)
			none := patchListener(controller)

			at := time.Date(2026, 12, 23, 12, 53, 56, 0, time.UTC)

			for i, talkgroup := range []uint{200, 300, 100} {
				controller.IngestCall(&Call{System: 1, Talkgroup: talkgroup, Source: uint(4401), DateTime: at, Audio: []byte{byte(i + 1)}, AudioName: "a.wav"})
				drainEmits(controller)
			}

			for who, listener := range map[string]*Client{"main": main, "patched": patched, "both": both} {
				calls := callsSent(t, listener)
				if len(calls) != 1 {
					t.Errorf("%s listener was sent %d calls, want 1", who, len(calls))
					continue
				}
				if len(calls[0].Audio) == 0 {
					t.Errorf("%s listener was sent a call with no audio", who)
				}
			}

			if calls := callsSent(t, none); len(calls) != 0 {
				t.Errorf("a listener with every talkgroup off was sent %d calls", len(calls))
			}
		})
	}
}

// A sibling landing while the Delayer still holds the call must not release it
// early: it goes out once, to everyone, when the hold ends.
func TestPatchDoesNotReleaseADelayedCall(t *testing.T) {
	db := newTestDatabase(t)
	defer db.Sql.Close()

	controller := newAutoPatchController(t, db)
	controller.Options.AutoDetectPatches = true
	controller.Systems.List[0].Delay = 3600

	patched := patchListener(controller, 300)
	at := time.Now().UTC()

	controller.IngestCall(&Call{System: 1, Talkgroup: 200, Source: uint(4401), DateTime: at, Audio: []byte{1}, AudioName: "a.wav"})
	controller.IngestCall(&Call{System: 1, Talkgroup: 300, Source: uint(4401), DateTime: at, Audio: []byte{2}, AudioName: "b.wav"})
	drainEmits(controller)

	if calls := callsSent(t, patched); len(calls) != 0 {
		t.Fatalf("the held call went out early")
	}

	// End the hold by hand, the way the Delayer's timer does.
	if len(controller.Delayer.timers) != 1 {
		t.Fatalf("%d calls are held, want 1", len(controller.Delayer.timers))
	}

	for id, timer := range controller.Delayer.timers {
		timer.Stop()

		call, err := controller.Calls.GetCall(id, db)
		if err != nil {
			t.Fatal(err)
		}

		controller.dispatchToClients(call)
	}

	if calls := callsSent(t, patched); len(calls) != 1 {
		t.Errorf("sent %d calls after the hold, want 1", len(calls))
	}
}

// A call read back from the database carries its patches as decoded JSON.
func TestLivefeedReadsPatchesFromTheDatabase(t *testing.T) {
	livefeed := NewLivefeed()
	livefeed.Matrix[1] = map[uint]bool{300: true}

	if !livefeed.IsEnabled(&Call{System: 1, Talkgroup: 200, Patches: []any{float64(300)}}) {
		t.Error("a stored call patched to an enabled talkgroup reads as disabled")
	}
}
