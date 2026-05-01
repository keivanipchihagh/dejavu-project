package models

import "fmt"

// Timeframe identifies a candle resolution (e.g. 1 minute, 1 hour, 1 day).
// Replaces the older Interval model which used a string primary key.
//
// Group is the coarse bucket the frontend uses to group entries in the
// timeframe dropdown ("Minutes", "Hours", "Days"). It is stored on the
// row instead of derived client-side so the backend stays the single
// source of truth. The DB column is "group" (a SQL reserved word, so
// quoted in the repo's column list).
type Timeframe struct {
	Id      int32  `json:"id"`
	Acronym string `json:"acronym"`
	Name    string `json:"name"`
	Seconds int64  `json:"seconds"`
	Enabled bool   `json:"enabled"`
	Group   string `json:"group"`
}

func (t *Timeframe) String() string {
	return fmt.Sprintf("Timeframe{Id: %d, Acronym: %s, Name: %s}", t.Id, t.Acronym, t.Name)
}
