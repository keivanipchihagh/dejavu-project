package utils

import (
	"testing"
	"time"

	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/structpb"
)

// --- ParseParameters / applyDefaults -----------------------------------------

type flatParams struct {
	Period int     `json:"period" default:"14"`
	Field  string  `json:"field"  default:"close"`
	Rate   float64 `json:"rate"   default:"0.5"`
	Flag   bool    `json:"flag"   default:"true"`
}

type innerParams struct {
	Period int    `json:"period" default:"7"`
	Field  string `json:"field"  default:"open"`
}

type embeddedParams struct {
	innerParams
	Extra string `json:"extra" default:"bonus"`
}

func emptyStruct(t *testing.T) *structpb.Struct {
	t.Helper()
	s, err := structpb.NewStruct(map[string]any{})
	require.NoError(t, err)
	return s
}

func structWith(t *testing.T, vals map[string]any) *structpb.Struct {
	t.Helper()
	s, err := structpb.NewStruct(vals)
	require.NoError(t, err)
	return s
}

func TestParseParameters_AppliesDefaultsWhenFieldsMissing(t *testing.T) {
	result, err := ParseParameters[flatParams](emptyStruct(t))
	require.NoError(t, err)
	assert.Equal(t, 14, result.Period)
	assert.Equal(t, "close", result.Field)
	assert.InDelta(t, 0.5, result.Rate, 1e-9)
	assert.True(t, result.Flag)
}

func TestParseParameters_ExplicitValueOverridesDefault(t *testing.T) {
	result, err := ParseParameters[flatParams](structWith(t, map[string]any{
		"period": 21.0,
		"field":  "high",
	}))
	require.NoError(t, err)
	assert.Equal(t, 21, result.Period)
	assert.Equal(t, "high", result.Field)
	// Unset fields still get defaults.
	assert.InDelta(t, 0.5, result.Rate, 1e-9)
}

func TestParseParameters_AppliesDefaultsForEmbeddedStruct(t *testing.T) {
	result, err := ParseParameters[embeddedParams](emptyStruct(t))
	require.NoError(t, err)
	assert.Equal(t, 7, result.Period)
	assert.Equal(t, "open", result.Field)
	assert.Equal(t, "bonus", result.Extra)
}

func TestParseParameters_NilStructReturnsDefaults(t *testing.T) {
	// nil proto Struct marshals to "{}" — same as empty struct.
	result, err := ParseParameters[flatParams](nil)
	require.NoError(t, err)
	assert.Equal(t, 14, result.Period)
	assert.Equal(t, "close", result.Field)
}

// Regression: before the fix, an empty parameters struct caused a panic in RSI
// because Field stayed "" and ExtractFieldValues hit the default branch.
func TestParseParameters_RsiFieldDefaultPreventsPanic(t *testing.T) {
	type rsiLike struct {
		Period int        `json:"period" default:"14"`
		Field  FieldType  `json:"field"  default:"close"`
	}
	result, err := ParseParameters[rsiLike](emptyStruct(t))
	require.NoError(t, err)
	assert.Equal(t, FieldClose, result.Field, "empty parameters must resolve to default field 'close'")
}

// --- ExtractFieldValue -------------------------------------------------------

func makeCandle() models.CandleStick {
	return models.CandleStick{
		Timestamp: time.Now(),
		Open:      1.0,
		High:      2.0,
		Low:       3.0,
		Close:     4.0,
		Volume:    5.0,
	}
}

func TestExtractFieldValue_AllValidFields(t *testing.T) {
	c := makeCandle()
	cases := []struct {
		field FieldType
		want  float64
	}{
		{FieldOpen, 1.0},
		{FieldHigh, 2.0},
		{FieldLow, 3.0},
		{FieldClose, 4.0},
		{FieldVolume, 5.0},
	}
	for _, tc := range cases {
		got, err := ExtractFieldValue(c, tc.field)
		require.NoError(t, err, "field=%s", tc.field)
		assert.Equal(t, tc.want, got, "field=%s", tc.field)
	}
}

func TestExtractFieldValue_InvalidFieldReturnsError(t *testing.T) {
	_, err := ExtractFieldValue(makeCandle(), "invalid")
	require.Error(t, err)
	assert.ErrorIs(t, err, pkg.ErrInvalidParameters)
}

func TestExtractFieldValue_EmptyFieldReturnsError(t *testing.T) {
	_, err := ExtractFieldValue(makeCandle(), "")
	require.Error(t, err)
	assert.ErrorIs(t, err, pkg.ErrInvalidParameters)
}

// --- ExtractFieldValues ------------------------------------------------------

func makeCandles(n int, close float64) []models.CandleStick {
	out := make([]models.CandleStick, n)
	for i := range out {
		out[i] = models.CandleStick{Close: close, Open: close + 1, High: close + 2, Low: close - 1, Volume: 100}
	}
	return out
}

func TestExtractFieldValues_ReturnsCorrectSlice(t *testing.T) {
	candles := makeCandles(3, 10.0)
	vals, err := ExtractFieldValues(candles, FieldClose)
	require.NoError(t, err)
	assert.Equal(t, []float64{10, 10, 10}, vals)
}

func TestExtractFieldValues_InvalidFieldPropagatesError(t *testing.T) {
	_, err := ExtractFieldValues(makeCandles(5, 1.0), "bogus")
	require.Error(t, err)
	assert.ErrorIs(t, err, pkg.ErrInvalidParameters)
}

func TestExtractFieldValues_EmptySliceReturnsEmpty(t *testing.T) {
	vals, err := ExtractFieldValues(nil, FieldClose)
	require.NoError(t, err)
	assert.Empty(t, vals)
}
