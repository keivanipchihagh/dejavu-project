package indicators

import (
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/utils"
	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/go-playground/validator/v10"
	"github.com/shopspring/decimal"
	"google.golang.org/protobuf/types/known/structpb"
)

type Kama struct {
	BaseIndicator[KamaParams]
}

type KamaParams struct {
	Period int       `json:"period" validate:"gte=2,lte=200" min:"2" max:"200" step:"1" default:"20"`
	Field  FieldType `json:"field" validate:"oneof=open high low close volume" default:"close" options:"open,high,low,close,volume"`
}

type KamaOutput struct {
	Kama []decimal.Decimal `json:"kama"`
}

func NewKama() *Kama {
	return &Kama{
		BaseIndicator: BaseIndicator[KamaParams]{
			Id:          "kama",
			Name:        "Kaufman Adaptive Moving Average",
			Acronym:     "KAMA",
			Description: "The Kaufman Adaptive Moving Average (KAMA) adapts to market conditions by adjusting its smoothing factor based on market efficiency.",
			Category:    "trend",
			Tags:        []string{"trend", "moving average", "adaptive", "kaufman"},
		},
	}
}

func (i *Kama) Metadata() models.Indicator {
	return models.Indicator{
		Id:          i.Id,
		Name:        i.Name,
		Acronym:     i.Acronym,
		Description: i.Description,
		Category:    i.Category,
		Tags:        i.Tags,
		Parameters:  KamaParams{},
	}
}

func (i *Kama) ParseParams(s *structpb.Struct) (any, error) {
	return ParseParams[KamaParams](s)
}

// Run calculates the Kaufman Adaptive Moving Average (KAMA) for a given set of candlesticks
func (i *Kama) Run(parameters any, candlesticks []*hermesModels.CandleStick) (map[string][]decimal.Decimal, error) {
	validate := validator.New()
	if err := validate.Struct(parameters); err != nil {
		return nil, err
	}
	params := parameters.(KamaParams)

	// Extract values from candlesticks based on the specified field
	values := ExtractFieldValues(candlesticks, params.Field)
	n := len(values)
	period := params.Period
	if n < period {
		output := KamaOutput{Kama: make([]decimal.Decimal, 0)}
		return utils.StructToMap(output), nil
	}

	// Preallocate result slice
	kama := make([]decimal.Decimal, n-period+1)

	// Initialize first KAMA value as SMA
	sum := decimal.Zero
	for j := 0; j < period; j++ {
		sum = sum.Add(values[j])
	}
	kama[0] = sum.Div(decimal.NewFromInt(int64(period)))

	// Calculate KAMA for subsequent values
	for j := period; j < n; j++ {
		idx := j - period + 1

		// Calculate efficiency ratio
		change := values[j].Sub(values[j-period])
		volatility := decimal.Zero
		for k := 0; k < period; k++ {
			volatility = volatility.Add(values[j-k].Sub(values[j-k-1]).Abs())
		}

		var efficiencyRatio decimal.Decimal
		if volatility.Equal(decimal.Zero) {
			efficiencyRatio = decimal.Zero
		} else {
			efficiencyRatio = change.Abs().Div(volatility)
		}

		// Calculate smoothing constant
		fastSC := decimal.NewFromFloat(2.0 / (2.0 + 1.0))  // 2/(2+1) = 0.6667
		slowSC := decimal.NewFromFloat(2.0 / (30.0 + 1.0)) // 2/(30+1) = 0.0645
		smoothingConstant := efficiencyRatio.Mul(fastSC.Sub(slowSC)).Add(slowSC)

		// Calculate KAMA
		kama[idx] = kama[idx-1].Add(smoothingConstant.Mul(values[j].Sub(kama[idx-1])))
	}

	output := KamaOutput{Kama: kama}
	return utils.StructToMap(output), nil
}
