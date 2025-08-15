package models

// ===========================================================================
// Bybit Ping
// ===========================================================================

type BybitPingMessage struct {
	Op    string `json:"op"`
	ReqId string `json:"req_id"`
}
