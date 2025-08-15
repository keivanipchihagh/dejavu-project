package models

// ===========================================================================
// Bybit Pong
// ===========================================================================

type BybitPongMessage struct {
	Success bool   `json:"success"`
	RetMsg  string `json:"ret_msg"`
	ConnID  string `json:"conn_id"`
	Op      string `json:"op"`
}
