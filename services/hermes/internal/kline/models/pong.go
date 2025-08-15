package models

// BybitPongMessage represents a pong response from Bybit WebSocket API.
type BybitPongMessage struct {
	Success bool   `json:"success"`
	RetMsg  string `json:"ret_msg"`
	ConnID  string `json:"conn_id"`
	Op      string `json:"op"`
}
