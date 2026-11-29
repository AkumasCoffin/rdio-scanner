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
	"reflect"
	"testing"
	"time"
)

func newAutoPatchController(t *testing.T, db *Database) *Controller {
	t.Helper()

	controller := &Controller{
		Accesses:            NewAccesses(),
		Calls:               NewCalls(),
		Clients:             NewClients(),
		Database:            db,
		Downstreams:         NewDownstreams(),
		FFMpeg:              NewFFMpeg(),
		Groups:              NewGroups(),
		Logs:                &Logs{},
		Options:             NewOptions(),
		Patches:             NewPatches(),
		Plugins:             NewPlugins(),
		Systems:             NewSystems(),
		Tags:                NewTags(),
		clientEmitQueue:     make(chan *Call, 16),
		downstreamEmitQueue: make(chan *Call, 16),
		emitLogThrottle:     NewLogThrottle(1, time.Minute),
	}
	controller.Delayer = NewDelayer(controller)
	controller.PluginDispatch = NewPluginDispatch(controller)
	controller.Systems.List = []*System{patchSystem()}
	controller.Options.DuplicateDetectionTimeFrame = 500

	return controller
}

func storedCalls(t *testing.T, db *Database) map[uint]string {
	t.Helper()

	rows, err := db.Query("select `talkgroup`, `patches` from `rdioScannerCalls` order by `id`")
	if err != nil {
		t.Fatalf("read calls: %v", err)
	}
	defer rows.Close()

	stored := map[uint]string{}

	for rows.Next() {
		var (
			talkgroup uint
			patches   string
		)

		if err := rows.Scan(&talkgroup, &patches); err != nil {
			t.Fatalf("scan: %v", err)
		}

		stored[talkgroup] = patches
	}

	return stored
}

// The whole path: two uploads of one transmission on two talkgroups no patch
// names. One call is kept, on the talkgroup that arrived first, carrying the
// other — and the copy sent downstream carries it too.
func TestIngestAutoDetectsAPatch(t *testing.T) {
	db := newTestDatabase(t)
	defer db.Sql.Close()

	controller := newAutoPatchController(t, db)
	controller.Options.AutoDetectPatches = true

	at := time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC)

	controller.IngestCall(&Call{System: 1, Talkgroup: 200, Source: uint(4401), DateTime: at, Audio: []byte{0x01}, AudioName: "a.wav"})
	controller.IngestCall(&Call{System: 1, Talkgroup: 300, Source: uint(4401), DateTime: at.Add(200 * time.Millisecond), Audio: []byte{0x02}, AudioName: "b.wav"})

	stored := storedCalls(t, db)

	if len(stored) != 1 {
		t.Fatalf("stored %v, want one call", stored)
	}

	if got, ok := stored[200]; !ok || got != "[300]" {
		t.Fatalf("stored %v, want talkgroup 200 patched with [300]", stored)
	}

	// Downstream waits for the sibling, then goes out patched.
	select {
	case forwarded := <-controller.downstreamEmitQueue:
		if forwarded.Talkgroup != 200 || !reflect.DeepEqual(forwarded.Patches, []uint{300}) {
			t.Errorf("forwarded talkgroup %v patches %v, want 200 with [300]", forwarded.Talkgroup, forwarded.Patches)
		}
	case <-time.After(patchDownstreamGrace + 3*time.Second):
		t.Fatal("the call was never forwarded downstream")
	}

	select {
	case extra := <-controller.downstreamEmitQueue:
		t.Errorf("a second call went downstream, on talkgroup %v", extra.Talkgroup)
	case <-time.After(patchDownstreamGrace + time.Second):
	}
}

// Off, a different radio, or a talkgroup a configured patch answers for: the
// two calls stay two calls.
func TestIngestLeavesUnrelatedCallsAlone(t *testing.T) {
	for _, tc := range []struct {
		name       string
		enabled    bool
		source     uint
		configured bool
	}{
		{name: "toggle off", enabled: false, source: 4401},
		{name: "different radio", enabled: true, source: 4402},
		{name: "first call's talkgroup is in a configured patch", enabled: true, source: 4401, configured: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := newTestDatabase(t)
			defer db.Sql.Close()

			controller := newAutoPatchController(t, db)
			controller.Options.AutoDetectPatches = tc.enabled

			if tc.configured {
				controller.Patches.List = []*Patch{{SystemId: 1, TalkgroupId: 100, Talkgroups: []uint{100, 200}}}
			}

			at := time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC)

			controller.IngestCall(&Call{System: 1, Talkgroup: 200, Source: uint(4401), DateTime: at, Audio: []byte{0x01}, AudioName: "a.wav"})
			controller.IngestCall(&Call{System: 1, Talkgroup: 300, Source: tc.source, DateTime: at, Audio: []byte{0x02}, AudioName: "b.wav"})

			if stored := storedCalls(t, db); len(stored) != 2 {
				t.Errorf("stored %v, want both calls kept", stored)
			}

			// Let any held downstream forward land before the database closes.
			time.Sleep(patchDownstreamGrace + time.Second)
		})
	}
}
