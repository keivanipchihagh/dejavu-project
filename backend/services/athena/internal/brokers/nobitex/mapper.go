package nobitex

import "github.com/dejavu-project/services/artemis/pkg/models"

// MapSymbols converts canonical DB symbols to Nobitex-native symbol strings.
// Nobitex market format: <ACRONYM>USDT
func MapSymbols(symbols []models.Symbol) []string {
	result := make([]string, 0, len(symbols))
	for _, s := range symbols {
		result = append(result, s.Acronym+"USDT")
	}
	return result
}
