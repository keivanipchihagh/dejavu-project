package models

// ===========================================================================
// Kucoin Auth
// ===========================================================================

type KucoinAuthRequestMessage struct{}

type KucoinAuthResponseMessage struct {
	Op   string `json:"op"`
	Data struct {
		Token           string `json:"token"`
		InstanceServers []struct {
			Endpoint     string `json:"endpoint"`
			Encrypt      bool   `json:"encrypt"`
			Protocol     string `json:"protocol"`
			PingInterval int    `json:"pingInterval"`
			PingTimeout  int    `json:"pingTimeout"`
		} `json:"instanceServers"`
	} `json:"data"`
}
