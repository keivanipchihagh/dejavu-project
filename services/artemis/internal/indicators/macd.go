package indicators

import (
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/utils"
	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/go-playground/validator/v10"
	"github.com/shopspring/decimal"
	"google.golang.org/protobuf/types/known/structpb"
)

type Macd struct {
	BaseIndicator[MacdParams]
}

type MacdParams struct {
	FastPeriod   int       `json:"fast_period" validate:"gte=2,lte=50" min:"2" max:"50" step:"1" default:"12"`
	SlowPeriod   int       `json:"slow_period" validate:"gte=2,lte=100,gtfield=FastPeriod" min:"2" max:"100" step:"1" default:"26"`
	SignalPeriod int       `json:"signal_period" validate:"gte=2,lte=50" min:"2" max:"50" step:"1" default:"9"`
	Field        FieldType `json:"field" validate:"oneof=open high low close volume" default:"close" options:"open,high,low,close,volume"`
}

type MacdOutput struct {
	MacdLine   []decimal.Decimal `json:"macd_line"`
	SignalLine []decimal.Decimal `json:"signal_line"`
	Histogram  []decimal.Decimal `json:"histogram"`
}

func NewMacd() *Macd {
	return &Macd{
		BaseIndicator: BaseIndicator[MacdParams]{
			Id:          "macd",
			Name:        "Moving Average Convergence Divergence",
			Acronym:     "MACD",
			Description: "The MACD is a trend-following momentum indicator that shows the relationship between two moving averages of an asset's price, consisting of the MACD line, signal line, and histogram.",
			Category:    "trend",
			Tags:        []string{"trend", "momentum", "moving average", "convergence", "divergence"},
		},
	}
}

func (i *Macd) Metadata() models.Indicator {
	return models.Indicator{
		Id:          i.Id,
		Name:        i.Name,
		Acronym:     i.Acronym,
		Description: i.Description,
		Category:    i.Category,
		Tags:        i.Tags,
		Parameters:  MacdParams{},
	}
}

func (i *Macd) ParseParams(s *structpb.Struct) (any, error) {
	return ParseParams[MacdParams](s)
}

// Run calculates the Moving Average Convergence Divergence (MACD) for a given set of candlesticks
func (i *Macd) Run(parameters any, candlesticks []*hermesModels.CandleStick) (map[string][]decimal.Decimal, error) {
	validate := validator.New()
	if err := validate.Struct(parameters); err != nil {
		return nil, err
	}
	params := parameters.(MacdParams)

	// Extract values from candlesticks based on the specified field
	values := ExtractFieldValues(candlesticks, params.Field)

	n := len(values)
	if n < params.SlowPeriod {
		output := MacdOutput{
			MacdLine:   make([]decimal.Decimal, 0),
			SignalLine: make([]decimal.Decimal, 0),
			Histogram:  make([]decimal.Decimal, 0),
		}
		return utils.StructToMap(output), nil
	}

	// Calculate fast EMA
	fastEMA := NewEma()
	fastEMAResultMap, err := fastEMA.Run(EmaParams{Period: params.FastPeriod, Field: params.Field}, candlesticks)
	if err != nil {
		return nil, err
	}
	fastEMAResult := fastEMAResultMap["ema"]

	// Calculate slow EMA
	slowEMA := NewEma()
	slowEMAResultMap, err := slowEMA.Run(EmaParams{Period: params.SlowPeriod, Field: params.Field}, candlesticks)
	if err != nil {
		return nil, err
	}
	slowEMAResult := slowEMAResultMap["ema"]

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
	// Convert macdLine to candlesticks format for EMA calculation
	signalCandlesticks := make([]*hermesModels.CandleStick, len(macdLine))
	for j, value := range macdLine {
		signalCandlesticks[j] = &hermesModels.CandleStick{Close: value}
	}

	signalEMA := NewEma()
	signalLineMap, err := signalEMA.Run(EmaParams{Period: params.SignalPeriod, Field: FieldClose}, signalCandlesticks)
	if err != nil {
		return nil, err
	}
	signalLine := signalLineMap["ema"]

	// Calculate histogram (MACD line - signal line)
	histogramLength := len(signalLine)
	histogram := make([]decimal.Decimal, histogramLength)

	// Align MACD line with signal line
	macdStart := len(macdLine) - histogramLength

	for j := range histogramLength {
		macdIdx := macdStart + j
		histogram[j] = macdLine[macdIdx].Sub(signalLine[j])
	}

	// Align MACD line with signal line for output
	alignedMacdLine := macdLine[macdStart:]

	output := MacdOutput{
		MacdLine:   alignedMacdLine,
		SignalLine: signalLine,
		Histogram:  histogram,
	}
	return utils.StructToMap(output), nil
}
