package models

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"time"
)

type Event struct {
	ID   uint   `gorm:"primaryKey" json:"id"`
	Hash string `gorm:"index:idx_event_hash,unique" json:"unique_hash"`
	City string `gorm:"size:255;not null" json:"city"`

	Address string `gorm:"type:text;not null;index:idx_event_address" json:"address"`

	Start time.Time `gorm:"column:start_at" json:"start_at"`
	End   time.Time `gorm:"column:end_at" json:"end_at"`

	CreatedAt time.Time `json:"created_at"`
}

func (e *Event) ResetHash() {
	data := fmt.Sprintf("%s|%s|%d|%d",
		e.City,
		e.Address,
		e.Start.UnixNano(),
		e.End.UnixNano(),
	)

	hash := sha256.Sum256([]byte(data))
	e.Hash = hex.EncodeToString(hash[:])
}

var clockMapper = map[int]string{
	0:  "🕛",
	1:  "🕐",
	2:  "🕑",
	3:  "🕒",
	4:  "🕓",
	5:  "🕔",
	6:  "🕕",
	7:  "🕖",
	8:  "🕗",
	9:  "🕘",
	10: "🕙",
	11: "🕚",
}

func getClockOf(hour int) string {
	return clockMapper[hour%12]
}

func (e *Event) StartClock() string {
	return getClockOf(e.Start.Hour())
}

func (e *Event) EndClock() string {
	return getClockOf(e.End.Hour())
}

// GroupEventsByStart batches events that share the exact same start time,
// preserving ascending order of the groups (and their members). Outages
// reported as one slot come back with identical parsed start timestamps, so
// they can be presented as a single item listing all affected addresses.
func GroupEventsByStart(events []Event) [][]Event {
	sorted := make([]Event, len(events))
	copy(sorted, events)
	sort.SliceStable(sorted, func(i, j int) bool {
		if !sorted[i].Start.Equal(sorted[j].Start) {
			return sorted[i].Start.Before(sorted[j].Start)
		}
		return sorted[i].Address < sorted[j].Address
	})

	groups := make([][]Event, 0)
	for _, ev := range sorted {
		if n := len(groups); n > 0 && groups[n-1][0].Start.Equal(ev.Start) {
			groups[n-1] = append(groups[n-1], ev)
			continue
		}
		groups = append(groups, []Event{ev})
	}
	return groups
}
