package nobitex

import "strings"

// canonicalToNative converts a canonical symbol (e.g. "BTC") to the
// Nobitex-native market symbol (e.g. "BTCUSDT").
func (b *Broker) canonicalToNative(symbol string) string {
	return symbol + "USDT"
}

// nativeToCanonical converts a Nobitex-native market symbol (e.g. "BTCUSDT")
// back to the canonical symbol (e.g. "BTC"). Returns ok=false if the native
// symbol does not match the expected Nobitex format or is not a subscribed
// symbol.
func (b *Broker) nativeToCanonical(symbol string) (string, bool) {
	if !strings.HasSuffix(symbol, "USDT") || len(symbol) == len("USDT") {
		return "", false
	}
	canonical := strings.TrimSuffix(symbol, "USDT")
	if _, ok := b.symbols[canonical]; !ok {
		return "", false
	}
	return canonical, true
}

// candleChannel builds the Centrifugo channel name for a canonical symbol's
// 1m candles (e.g. "BTC" -> "public:candle-BTCUSDT-1m").
func (b *Broker) candleChannel(canonical string) string {
	return "public:candle-" + b.canonicalToNative(canonical) + "-1"
}

// parseMarket extracts the native market symbol from a candle channel name.
// Channel format: public:candle-{MARKET}-{resolution}.
func parseMarket(channel string) (string, bool) {
	const prefix = "public:candle-"
	if !strings.HasPrefix(channel, prefix) {
		return "", false
	}
	rest := channel[len(prefix):]
	i := strings.LastIndex(rest, "-")
	if i <= 0 {
		return "", false
	}
	return rest[:i], true
}
