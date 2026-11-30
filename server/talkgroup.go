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
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"
)

type Talkgroup struct {
	Frequency  any `json:"frequency"`
	group      string
	GroupId    uint   `json:"groupId"`
	Id         uint   `json:"id"`
	Label      string `json:"label"`
	Led        any    `json:"led"`
	Led2       any    `json:"led2"`
	Name       string `json:"name"`
	Order      uint   `json:"order"`
	TagId      uint   `json:"tagId"`
	Delay      uint   `json:"delay"`
	Alert      string `json:"alert"`
	tag        string

	// stored is what this talkgroup looked like when it was last read from
	// the database: see Units.Write.
	stored string
}

// signature is every stored field of the talkgroup, as text, for telling
// whether it has changed since it was read.
//
// The optional fields are compared by what they mean, not by how they are
// held: a frequency of zero and no frequency are the same stored value, as are
// an empty LED and none. A talkgroup read from the table and the same one sent
// back by the admin form differ in exactly those ways and in nothing else.
func (talkgroup *Talkgroup) signature() string {
	return fmt.Sprintf("%s\x00%d\x00%d\x00%s\x00%s\x00%s\x00%s\x00%d\x00%d\x00%d\x00%s",
		signatureOptional(talkgroup.Frequency), talkgroup.GroupId, talkgroup.Id, talkgroup.Label,
		signatureOptional(talkgroup.Led), signatureOptional(talkgroup.Led2),
		talkgroup.Name, talkgroup.Order, talkgroup.TagId, talkgroup.Delay, talkgroup.Alert)
}

// signatureOptional renders an optional column for a signature: nothing for
// unset, zero or empty, the value otherwise.
func signatureOptional(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case uint:
		if x == 0 {
			return ""
		}
	case int:
		if x == 0 {
			return ""
		}
	case float64:
		if x == 0 {
			return ""
		}
	}

	return fmt.Sprintf("%v", v)
}

// configWriteBulkThreshold is how many changed rows make it worth reading the
// stored rows back before writing. See Units.Write.
const configWriteBulkThreshold = 32

// configInsertBatch is how many rows go into one insert statement.
const configInsertBatch = 200

func (talkgroup *Talkgroup) FromMap(m map[string]any) *Talkgroup {

	if v, ok := jsonUint(m["id"]); ok {
		talkgroup.Id = v
	}

	if v, ok := jsonUint(m["frequency"]); ok {
		talkgroup.Frequency = v
	}

	switch v := m["group"].(type) {
	case string:
		talkgroup.group = v
	}

	if v, ok := jsonUint(m["groupId"]); ok {
		talkgroup.GroupId = v
	}

	switch v := m["label"].(type) {
	case string:
		talkgroup.Label = v
	}

	switch v := m["led"].(type) {
	case string:
		talkgroup.Led = v
	}

	switch v := m["led2"].(type) {
	case string:
		talkgroup.Led2 = v
	}

	switch v := m["name"].(type) {
	case string:
		talkgroup.Name = v
	}

	if v, ok := jsonUint(m["order"]); ok {
		talkgroup.Order = v
	}

	switch v := m["tag"].(type) {
	case string:
		talkgroup.tag = v
	}

	if v, ok := jsonUint(m["tagId"]); ok {
		talkgroup.TagId = v
	}

	if v, ok := jsonUint(m["delay"]); ok {
		talkgroup.Delay = v
	}

	switch v := m["alert"].(type) {
	case string:
		talkgroup.Alert = v
	}

	return talkgroup
}

type TalkgroupMap map[string]any

type Talkgroups struct {
	List  []*Talkgroup
	mutex sync.Mutex
}

func NewTalkgroups() *Talkgroups {
	return &Talkgroups{
		List:  []*Talkgroup{},
		mutex: sync.Mutex{},
	}
}

func (talkgroups *Talkgroups) FromMap(f []any) *Talkgroups {
	talkgroups.mutex.Lock()
	defer talkgroups.mutex.Unlock()

	talkgroups.List = []*Talkgroup{}

	for _, r := range f {
		switch m := r.(type) {
		case map[string]any:
			talkgroup := &Talkgroup{}
			talkgroup.FromMap(m)
			talkgroups.List = append(talkgroups.List, talkgroup)
		}
	}

	return talkgroups
}

func (talkgroups *Talkgroups) GetTalkgroup(f any) (system *Talkgroup, ok bool) {
	talkgroups.mutex.Lock()
	defer talkgroups.mutex.Unlock()

	switch v := f.(type) {
	case uint:
		for _, talkgroup := range talkgroups.List {
			if talkgroup.Id == v {
				return talkgroup, true
			}
		}
	case string:
		for _, talkgroup := range talkgroups.List {
			if talkgroup.Label == v {
				return talkgroup, true
			}
		}
	}

	return nil, false
}

func (talkgroups *Talkgroups) Read(db *Database, systemId uint) error {
	var (
		err       error
		frequency sql.NullFloat64
		led       sql.NullString
		led2      sql.NullString
		rows      *sql.Rows
	)

	talkgroups.mutex.Lock()
	defer talkgroups.mutex.Unlock()

	// Built aside and swapped in on success: see Groups.Read.
	list := []*Talkgroup{}

	formatError := func(err error) error {
		return fmt.Errorf("talkgroups.read: %v", err)
	}

	var alert sql.NullString
	if rows, err = db.Query("select `frequency`, `groupId`, `id`, `label`, `led`, `led2`, `name`, `order`, `tagId`, `delay`, `alert` from `rdioScannerTalkgroups` where `systemId` = ?", systemId); err != nil {
		return formatError(err)
	}

	for rows.Next() {
		talkgroup := &Talkgroup{}

		if err = rows.Scan(&frequency, &talkgroup.GroupId, &talkgroup.Id, &talkgroup.Label, &led, &led2, &talkgroup.Name, &talkgroup.Order, &talkgroup.TagId, &talkgroup.Delay, &alert); err != nil {
			break
		}

		if alert.Valid {
			talkgroup.Alert = alert.String
		}

		if frequency.Valid && frequency.Float64 > 0 {
			talkgroup.Frequency = uint(frequency.Float64)
		}

		if led.Valid && len(led.String) > 0 {
			talkgroup.Led = led.String
		}

		if led2.Valid && len(led2.String) > 0 {
			talkgroup.Led2 = led2.String
		}

		list = append(list, talkgroup)
	}

	if err == nil {
		err = rows.Err()
	}

	rows.Close()

	if err != nil {
		return formatError(err)
	}

	sort.Slice(list, func(i int, j int) bool {
		return list[i].Order < list[j].Order
	})

	for _, talkgroup := range list {
		talkgroup.stored = talkgroup.signature()
	}

	talkgroups.List = list

	return nil
}

func (talkgroups *Talkgroups) Write(db *Database, systemId uint) error {
	var (
		err  error
		ids  = []uint{}
		rows *sql.Rows
	)

	talkgroups.mutex.Lock()
	defer talkgroups.mutex.Unlock()

	formatError := func(err error) error {
		return fmt.Errorf("talkgroups.write: %v", err)
	}

	if rows, err = db.Query("select `id` from `rdioScannerTalkgroups` where `systemId` = ?", systemId); err != nil {
		return formatError(err)
	}

	listed := make(map[uint]bool, len(talkgroups.List))
	for _, talkgroup := range talkgroups.List {
		listed[talkgroup.Id] = true
	}

	present := map[uint]bool{}

	for rows.Next() {
		var id uint
		if err = rows.Scan(&id); err != nil {
			break
		}
		present[id] = true
		if !listed[id] {
			ids = append(ids, id)
		}
	}

	rows.Close()

	if err != nil {
		return formatError(err)
	}

	if len(ids) > 0 {
		if b, err := json.Marshal(ids); err == nil {
			s := string(b)
			s = strings.ReplaceAll(s, "[", "(")
			s = strings.ReplaceAll(s, "]", ")")
			q := fmt.Sprintf("delete from `rdioScannerTalkgroups` where `id` in %v and `systemId` = %v", s, systemId)
			if _, err = db.Exec(q); err != nil {
				return formatError(err)
			}
		}
	}

	// See Units.Write: the same three steps, for the same reasons.
	dirty := []*Talkgroup{}

	for _, talkgroup := range talkgroups.List {
		if talkgroup.stored != "" && talkgroup.stored == talkgroup.signature() && present[talkgroup.Id] {
			continue
		}

		dirty = append(dirty, talkgroup)
	}

	if len(dirty) == 0 {
		return nil
	}

	held := map[uint]string{}

	if len(dirty) > configWriteBulkThreshold {
		var (
			alert     sql.NullString
			frequency sql.NullFloat64
			led       sql.NullString
			led2      sql.NullString
		)

		if rows, err = db.Query("select `frequency`, `groupId`, `id`, `label`, `led`, `led2`, `name`, `order`, `tagId`, `delay`, `alert` from `rdioScannerTalkgroups` where `systemId` = ?", systemId); err != nil {
			return formatError(err)
		}

		for rows.Next() {
			row := &Talkgroup{}

			if err = rows.Scan(&frequency, &row.GroupId, &row.Id, &row.Label, &led, &led2, &row.Name, &row.Order, &row.TagId, &row.Delay, &alert); err != nil {
				break
			}

			if alert.Valid {
				row.Alert = alert.String
			}

			if frequency.Valid && frequency.Float64 > 0 {
				row.Frequency = uint(frequency.Float64)
			}

			if led.Valid {
				row.Led = led.String
			}

			if led2.Valid {
				row.Led2 = led2.String
			}

			held[row.Id] = row.signature()
		}

		if err == nil {
			err = rows.Err()
		}

		rows.Close()

		if err != nil {
			return formatError(err)
		}
	}

	inserts := []*Talkgroup{}
	queued := map[uint]int{}

	for _, talkgroup := range dirty {
		if !present[talkgroup.Id] {
			// The same id listed twice: the later one wins, as it did when
			// the second was written over the first.
			if at, ok := queued[talkgroup.Id]; ok {
				inserts[at] = talkgroup
			} else {
				queued[talkgroup.Id] = len(inserts)
				inserts = append(inserts, talkgroup)
			}

			continue
		}

		if signature, ok := held[talkgroup.Id]; ok && signature == talkgroup.signature() {
			continue
		}

		if _, err = db.Exec("update `rdioScannerTalkgroups` set `frequency` = ?, `groupId` = ?, `label` = ?, `led` = ?, `led2` = ?, `name` = ?, `order` = ?, `tagId` = ?, `delay` = ?, `alert` = ? where `id` = ? and `systemId` = ?", talkgroup.Frequency, talkgroup.GroupId, talkgroup.Label, talkgroup.Led, talkgroup.Led2, talkgroup.Name, talkgroup.Order, talkgroup.TagId, talkgroup.Delay, talkgroup.Alert, talkgroup.Id, systemId); err != nil {
			return formatError(err)
		}
	}

	for start := 0; start < len(inserts); start += configInsertBatch {
		end := start + configInsertBatch
		if end > len(inserts) {
			end = len(inserts)
		}

		marks := make([]string, 0, end-start)
		args := make([]any, 0, (end-start)*12)

		for _, talkgroup := range inserts[start:end] {
			marks = append(marks, "(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)")
			args = append(args, talkgroup.Frequency, talkgroup.GroupId, talkgroup.Id, talkgroup.Label, talkgroup.Led, talkgroup.Led2, talkgroup.Name, talkgroup.Order, systemId, talkgroup.TagId, talkgroup.Delay, talkgroup.Alert)
		}

		if _, err = db.Exec("insert into `rdioScannerTalkgroups` (`frequency`, `groupId`, `id`, `label`, `led`, `led2`, `name`, `order`, `systemId`, `tagId`, `delay`, `alert`) values "+strings.Join(marks, ", "), args...); err != nil {
			return formatError(err)
		}
	}

	return nil
}

type TalkgroupsMap []TalkgroupMap

// MarshalJSON renders the talkgroups as the list they are.
//
// Without it a system encodes as `"talkgroups": {"List": [...]}`, which is
// the struct, not the data — and that is what plugins were handed through
// rdio.models.systems. Worse than unreadable: the model's set and remove
// encode the systems, change one, and decode them back, and decoding only
// accepts a list. Every system came back with no talkgroups, the write that
// followed deleted the rows, and one plugin adding one system emptied the
// talkgroup and unit tables for the whole server.
func (talkgroups *Talkgroups) MarshalJSON() ([]byte, error) {
	if talkgroups == nil || talkgroups.List == nil {
		return []byte("[]"), nil
	}

	return json.Marshal(talkgroups.List)
}
