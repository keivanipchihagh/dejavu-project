package models

import "fmt"

// Timeframe identifies a candle resolution (e.g. 1 minute, 1 hour, 1 day).
// Replaces the older Interval model which used a string primary key.
type Timeframe struct {
	Id      int32  `json:"id"`
	Acronym string `json:"acronym"`
	Name    string `json:"name"`
	Seconds int64  `json:"seconds"`
	Enabled bool   `json:"enabled"`
}

func (t *Timeframe) String() string {
	return fmt.Sprintf("Timeframe{Id: %d, Acronym: %s, Name: %s}", t.Id, t.Acronym, t.Name)
}
