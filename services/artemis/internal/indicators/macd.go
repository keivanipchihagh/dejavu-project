package indicators

import (
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/go-playground/validator/v10"
	"github.com/shopspring/decimal"
	"google.golang.org/protobuf/types/known/structpb"
)

type MACD struct {
	BaseIndicator[MACDParams]
}

type MACDParams struct {
	FastPeriod   int `json:"fast_period" validate:"gt=0" min:"2" max:"50" step:"1" default:"12"`
	SlowPeriod   int `json:"slow_period" validate:"gt=0,gtfield=FastPeriod" min:"2" max:"100" step:"1" default:"26"`
	SignalPeriod int `json:"signal_period" validate:"gt=0" min:"2" max:"50" step:"1" default:"9"`
}

func NewMACD() *MACD {
	return &MACD{
		BaseIndicator: BaseIndicator[MACDParams]{
			Id:          "macd",
			Name:        "Moving Average Convergence Divergence",
			Acronym:     "MACD",
			Description: "The MACD is a trend-following momentum indicator that shows the relationship between two moving averages of an asset's price, consisting of the MACD line, signal line, and histogram.",
			Category:    "trend",
			Tags:        []string{"trend", "momentum", "moving average", "convergence", "divergence"},
		},
	}
}

func (i *MACD) Metadata() models.Indicator {
	return models.Indicator{
		Id:          i.Id,
		Name:        i.Name,
		Acronym:     i.Acronym,
		Description: i.Description,
		Category:    i.Category,
		Tags:        i.Tags,
		Parameters:  MACDParams{},
	}
}

func (i *MACD) ParseParams(s *structpb.Struct) (any, error) {
	return ParseParams[MACDParams](s)
}

// Run calculates the Moving Average Convergence Divergence (MACD) for a given set of values
func (i *MACD) Run(parameters any, values []decimal.Decimal) ([]decimal.Decimal, error) {
	validate := validator.New()
	if err := validate.Struct(parameters); err != nil {
		return nil, err
	}
	params := parameters.(MACDParams)
	n := len(values)
	if n < params.SlowPeriod {
		return make([]decimal.Decimal, 0), nil
	}

	// Calculate fast EMA
	fastEMA := NewEMA()
	fastEMAResult, err := fastEMA.Run(EMAParams{Period: params.FastPeriod}, values)
	if err != nil {
		return nil, err
	}

	// Calculate slow EMA
	slowEMA := NewEMA()
	slowEMAResult, err := slowEMA.Run(EMAParams{Period: params.SlowPeriod}, values)
	if err != nil {
		return nil, err
	}

	// Calculate how many MACD values we can compute
	macdLength := len(slowEMAResult)
	if len(fastEMAResult) < macdLength {
		macdLength = len(fastEMAResult)
	}

	// Calculate MACD line (fast EMA - slow EMA)
	macdLine := make([]decimal.Decimal, macdLength)
	for j := range macdLength {
		fastIdx := len(fastEMAResult) - macdLength + j
		slowIdx := len(slowEMAResult) - macdLength + j
		macdLine[j] = fastEMAResult[fastIdx].Sub(slowEMAResult[slowIdx])
	}

	// Calculate signal line (EMA of MACD line)
	signalEMA := NewEMA()
	signalLine, err := signalEMA.Run(EMAParams{Period: params.SignalPeriod}, macdLine)
	if err != nil {
		return nil, err
	}

	// Calculate histogram (MACD line - signal line)
	histogramLength := len(signalLine)
	histogram := make([]decimal.Decimal, histogramLength)

	// Align MACD line with signal line
	macdStart := len(macdLine) - histogramLength

	for j := range histogramLength {
		macdIdx := macdStart + j
		histogram[j] = macdLine[macdIdx].Sub(signalLine[j])
	}

	// For simplicity, we'll return the MACD line
	// In a real implementation, you might want to return all three components
	// or create a struct to hold MACD line, signal line, and histogram
	if macdStart < 0 {
		macdStart = 0
	}
	if macdStart >= len(macdLine) {
		return make([]decimal.Decimal, 0), nil
	}
	return macdLine[macdStart:], nil
}
