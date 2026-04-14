package kucoin

import "github.com/dejavu-project/services/artemis/pkg/models"

// MapSymbols converts canonical DB symbols to KuCoin-native symbol strings.
// KuCoin kline topic format: /market/candles:BTC-USDT_1min
func MapSymbols(symbols []models.Symbol) []string {
	result := make([]string, 0, len(symbols))
	for _, s := range symbols {
		result = append(result, s.Acronym+"-USDT")
	}
	return result
}
