package models

type Symbol struct {
	ID       int    `json:"id"`
	BrokerID int    `json:"broker_id"`
	Symbol   string `json:"symbol"`
}
