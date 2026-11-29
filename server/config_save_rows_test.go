// Copyright (C) 2019-2026 Chrystian Huot <chrystian.huot@saubeo.solutions>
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
	"context"
	"database/sql"
	"fmt"
	"strings"
	"testing"
)

// countingExecutor passes everything through and notes the statements that
// write, which is how a test sees what a save actually sent.
type countingExecutor struct {
	inner  dbExecutor
	writes []string
}

func (c *countingExecutor) note(query string) {
	c.writes = append(c.writes, strings.SplitN(strings.TrimSpace(query), " ", 2)[0])
}

func (c *countingExecutor) Exec(query string, args ...any) (sql.Result, error) {
	c.note(query)
	return c.inner.Exec(query, args...)
}

func (c *countingExecutor) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	c.note(query)
	return c.inner.ExecContext(ctx, query, args...)
}

func (c *countingExecutor) Query(query string, args ...any) (*sql.Rows, error) {
	return c.inner.Query(query, args...)
}

func (c *countingExecutor) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return c.inner.QueryContext(ctx, query, args...)
}

func (c *countingExecutor) QueryRow(query string, args ...any) *sql.Row {
	return c.inner.QueryRow(query, args...)
}

func (c *countingExecutor) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	return c.inner.QueryRowContext(ctx, query, args...)
}

func countWrites(db *Database) (*Database, *countingExecutor) {
	counter := &countingExecutor{inner: db.Sql}

	return &Database{Config: db.Config, DateTimeFormat: db.DateTimeFormat, Sql: db.Sql, executor: counter}, counter
}

// What the admin form sends for one system: every talkgroup and unit, as plain
// JSON, with the optional talkgroup fields the way the form holds them.
func savedSystemForm(rowId any, talkgroups int, units int, edit func(kind string, id int, row map[string]any)) []any {
	system := map[string]any{"id": float64(1), "label": "County", "order": float64(1)}

	if rowId != nil {
		system["_id"] = float64(rowId.(uint))
	}

	tgs := []any{}
	for i := 1; i <= talkgroups; i++ {
		row := map[string]any{
			"id": float64(i), "label": fmt.Sprintf("TG %d", i), "name": fmt.Sprintf("Talkgroup %d", i),
			"groupId": float64(1), "tagId": float64(1), "order": float64(i),
			"frequency": nil, "led": nil, "led2": nil, "delay": float64(0), "alert": nil,
		}
		if edit != nil {
			edit("talkgroup", i, row)
		}
		tgs = append(tgs, row)
	}

	us := []any{}
	for i := 1; i <= units; i++ {
		row := map[string]any{"id": float64(i), "label": fmt.Sprintf("Unit %d", i), "order": float64(i)}
		if edit != nil {
			edit("unit", i, row)
		}
		us = append(us, row)
	}

	system["talkgroups"] = tgs
	system["units"] = us

	return []any{system}
}

// A save from the admin form sends every talkgroup and unit, changed or not.
// It used to write every one of them — a lookup and an update each — so
// changing one label on a server with 25,000 of them took 25 seconds on
// Postgres. Only what differs from the table is written now.
func TestAConfigSaveOnlyWritesTheRowsThatDiffer(t *testing.T) {
	db := newTestDatabase(t)
	defer db.Sql.Close()

	systems := NewSystems()
	systems.FromMap(savedSystemForm(nil, 100, 450, nil))

	counted, counter := countWrites(db)

	if err := systems.Write(counted); err != nil {
		t.Fatal(err)
	}

	// The system row, and the new rows many to a statement: 100 talkgroups in
	// one, 450 units in three. Postgres wraps the system row in a savepoint,
	// which is not a write.
	inserts := 0
	for _, w := range counter.writes {
		if w == "insert" {
			inserts++
		}
	}

	if inserts != 5 {
		t.Errorf("the first save sent %v, want five inserts", counter.writes)
	}

	if err := systems.Read(db); err != nil {
		t.Fatal(err)
	}

	if len(systems.List[0].Talkgroups.List) != 100 || len(systems.List[0].Units.List) != 450 {
		t.Fatalf("stored %d talkgroups and %d units, want 100 and 450", len(systems.List[0].Talkgroups.List), len(systems.List[0].Units.List))
	}

	rowId := systems.List[0].RowId

	// The same form again, nothing edited. Only the row of the system itself
	// is written; that is one statement and always was.
	systems.FromMap(savedSystemForm(rowId, 100, 450, nil))

	counted, counter = countWrites(db)

	if err := systems.Write(counted); err != nil {
		t.Fatal(err)
	}

	if got := strings.Join(counter.writes, " "); got != "update" {
		t.Errorf("a save that changed nothing sent [%s], want only the update of the system row", got)
	}

	// One talkgroup relabelled, one unit relabelled, one unit added, one unit
	// dropped from the list, and a talkgroup given a zero frequency and an
	// empty LED — which is what it already has.
	form := savedSystemForm(rowId, 100, 451, func(kind string, id int, row map[string]any) {
		switch {
		case kind == "talkgroup" && id == 7:
			row["label"] = "Renamed"
		case kind == "talkgroup" && id == 8:
			row["frequency"] = float64(0)
			row["led"] = ""
		case kind == "unit" && id == 9:
			row["label"] = "Relabelled"
		}
	})

	units := form[0].(map[string]any)["units"].([]any)
	form[0].(map[string]any)["units"] = append(units[:19], units[20:]...) // unit 20 removed

	systems.FromMap(form)

	counted, counter = countWrites(db)

	if err := systems.Write(counted); err != nil {
		t.Fatal(err)
	}

	writes := map[string]int{}
	for _, w := range counter.writes {
		writes[w]++
	}

	// The system row, the talkgroup and the unit; the dropped unit; the new one.
	if writes["update"] != 3 || writes["delete"] != 1 || writes["insert"] != 1 || len(counter.writes) != 5 {
		t.Errorf("the edit sent %v, want 3 updates, 1 delete and 1 insert", counter.writes)
	}

	if err := systems.Read(db); err != nil {
		t.Fatal(err)
	}

	system := systems.List[0]

	if tg, ok := system.Talkgroups.GetTalkgroup(uint(7)); !ok || tg.Label != "Renamed" {
		t.Error("the relabelled talkgroup was not stored")
	}

	labels := map[uint]string{}
	for _, unit := range system.Units.List {
		labels[unit.Id] = unit.Label
	}

	if len(labels) != 450 {
		t.Errorf("%d units stored, want 450", len(labels))
	}

	if labels[9] != "Relabelled" {
		t.Errorf("unit 9 is %q, want the new label", labels[9])
	}

	if labels[451] != "Unit 451" {
		t.Errorf("the added unit is %q", labels[451])
	}

	if _, ok := labels[20]; ok {
		t.Error("the unit dropped from the list is still stored")
	}
}

// The same id twice in one save used to end as one row holding the later
// entry, the second written over the first. It still does.
func TestAConfigSaveWithARepeatedIdKeepsTheLaterEntry(t *testing.T) {
	db := newTestDatabase(t)
	defer db.Sql.Close()

	form := savedSystemForm(nil, 1, 2, nil)
	system := form[0].(map[string]any)

	system["units"] = append(system["units"].([]any), map[string]any{"id": float64(2), "label": "Second entry", "order": float64(3)})
	system["talkgroups"] = append(system["talkgroups"].([]any), map[string]any{
		"id": float64(1), "label": "Second entry", "name": "Second entry", "groupId": float64(1), "tagId": float64(1), "order": float64(2),
	})

	systems := NewSystems()
	systems.FromMap(form)

	if err := systems.Write(db); err != nil {
		t.Fatalf("a repeated id failed the save: %v", err)
	}

	if err := systems.Read(db); err != nil {
		t.Fatal(err)
	}

	stored := systems.List[0]

	if len(stored.Units.List) != 2 || len(stored.Talkgroups.List) != 1 {
		t.Fatalf("stored %d units and %d talkgroups, want 2 and 1", len(stored.Units.List), len(stored.Talkgroups.List))
	}

	if stored.Talkgroups.List[0].Label != "Second entry" {
		t.Errorf("the talkgroup is %q, want the later entry", stored.Talkgroups.List[0].Label)
	}

	for _, unit := range stored.Units.List {
		if unit.Id == 2 && unit.Label != "Second entry" {
			t.Errorf("unit 2 is %q, want the later entry", unit.Label)
		}
	}
}
