package models

import "fmt"

// Market identifies a tradable pair on a specific broker. The base currency
// is held explicitly so display strings can be derived (e.g. "BTC/USDT")
// without the rest of the system having to assume USDT.
type Market struct {
	Id       int32  `json:"id"`
	BrokerId int32  `json:"broker_id"`
	Symbol   string `json:"symbol"`
	Base     string `json:"base"`
	Enabled  bool   `json:"enabled"`
}

// Pair returns the canonical "SYMBOL/BASE" display form (e.g. "BTC/USDT").
func (m *Market) Pair() string {
	return fmt.Sprintf("%s/%s", m.Symbol, m.Base)
}

func (m *Market) String() string {
	return fmt.Sprintf("Market{Id: %d, BrokerId: %d, Pair: %s}", m.Id, m.BrokerId, m.Pair())
}
