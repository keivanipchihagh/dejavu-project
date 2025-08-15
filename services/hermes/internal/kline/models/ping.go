package models

// BybitPingMessage represents a ping request from Bybit WebSocket API.
type BybitPingMessage struct {
	Op    string `json:"op"`
	ReqId string `json:"req_id"`
}
