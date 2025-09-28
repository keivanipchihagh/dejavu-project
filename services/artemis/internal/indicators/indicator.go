package indicators

import (
	"encoding/json"
	"reflect"
	"strconv"

	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/utils"
	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/go-playground/validator/v10"
	"github.com/shopspring/decimal"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/structpb"
)

var Registry = map[string]LegacyIndicator{
	"rsi":      &LegacyAdapter[RsiOutput]{indicator: NewRsi()},
	"sma":      &LegacyAdapter[SmaOutput]{indicator: NewSma()},
	"ema":      &LegacyAdapter[EmaOutput]{indicator: NewEma()},
	"atr":      &LegacyAdapter[AtrOutput]{indicator: NewAtr()},
	"macd":     &LegacyAdapter[MacdOutput]{indicator: NewMacd()},
	"wma":      &LegacyAdapter[WmaOutput]{indicator: NewWma()},
	"tema":     &LegacyAdapter[TemaOutput]{indicator: NewTema()},
	"hma":      &LegacyAdapter[HmaOutput]{indicator: NewHma()},
	"dema":     &LegacyAdapter[DemaOutput]{indicator: NewDema()},
	"tma":      &LegacyAdapter[TmaOutput]{indicator: NewTma()},
	"kama":     &LegacyAdapter[KamaOutput]{indicator: NewKama()},
	"cci":      &LegacyAdapter[CciOutput]{indicator: NewCci()},
	"boll":     &LegacyAdapter[BollingerBandsOutput]{indicator: NewBollingerBands()},
	"ichimoku": &LegacyAdapter[IchimokuOutput]{indicator: NewIchimoku()},
}

type BaseIndicator[T any] struct {
	Id          string
	Name        string
	Acronym     string
	Description string
	Category    string
	Tags        []string
}

// Generic indicator interface that allows specific output types
type Indicator[T any] interface {
	Metadata() models.Indicator
	ParseParams(*structpb.Struct) (any, error)
	Run(params any, candlesticks []hermesModels.CandleStick) (*T, error)
}

// Legacy interface for backward compatibility
type LegacyIndicator interface {
	Metadata() models.Indicator
	ParseParams(*structpb.Struct) (any, error)
	Run(params any, candlesticks []hermesModels.CandleStick) (map[string][]decimal.Decimal, error)
}

// Adapter to convert generic indicators to legacy interface
type LegacyAdapter[T any] struct {
	indicator Indicator[T]
}

func (a *LegacyAdapter[T]) Metadata() models.Indicator {
	return a.indicator.Metadata()
}

func (a *LegacyAdapter[T]) ParseParams(s *structpb.Struct) (any, error) {
	return a.indicator.ParseParams(s)
}

func (a *LegacyAdapter[T]) Run(params any, candlesticks []hermesModels.CandleStick) (map[string][]decimal.Decimal, error) {
	result, err := a.indicator.Run(params, candlesticks)
	if err != nil {
		return nil, err
	}
	return utils.StructToMap(result), nil
}

func ParseParams[T any](reqParams *structpb.Struct) (T, error) {
	var result T
	data, err := protojson.Marshal(reqParams)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(data, &result)
	return result, err
}

// calculateChanges returns the changes between consecutive values
func CalculateChanges(values []decimal.Decimal) []decimal.Decimal {
	if len(values) < 2 {
		return []decimal.Decimal{}
	}
	changes := make([]decimal.Decimal, len(values)-1)
	for j := 1; j < len(values); j++ {
		changes[j-1] = values[j].Sub(values[j-1])
	}
	return changes
}

// calculateLosses returns the absolute values of negative changes
func CalculateLosses(values []decimal.Decimal) []decimal.Decimal {
	if len(values) < 2 {
		return []decimal.Decimal{}
	}
	changes := make([]decimal.Decimal, len(values)-1)
	for j := 1; j < len(values); j++ {
		changes[j-1] = values[j].Sub(values[j-1])
		if changes[j-1].GreaterThan(decimal.Zero) {
			changes[j-1] = decimal.Zero
		} else if changes[j-1].LessThan(decimal.Zero) {
			// Convert negative changes to positive values for loss calculation
			changes[j-1] = changes[j-1].Abs()
		}
	}
	return changes
}

// calculateGains returns the absolute values of positive changes
func CalculateGains(values []decimal.Decimal) []decimal.Decimal {
	if len(values) < 2 {
		return []decimal.Decimal{}
	}
	changes := make([]decimal.Decimal, len(values)-1)
	for j := 1; j < len(values); j++ {
		changes[j-1] = values[j].Sub(values[j-1])
		if changes[j-1].LessThan(decimal.Zero) {
			changes[j-1] = decimal.Zero
		} else if changes[j-1].GreaterThan(decimal.Zero) {
			// Convert positive changes to positive values for gain calculation
			changes[j-1] = changes[j-1].Abs()
		}
	}
	return changes
}

// average returns the average value of a slice
func Average(values []decimal.Decimal) decimal.Decimal {
	var sum decimal.Decimal
	for _, v := range values {
		sum = sum.Add(v)
	}
	return sum.Div(decimal.NewFromInt(int64(len(values))))
}

// FieldType represents the field to extract from candlestick data
type FieldType string

const (
	FieldOpen   FieldType = "open"
	FieldHigh   FieldType = "high"
	FieldLow    FieldType = "low"
	FieldClose  FieldType = "close"
	FieldVolume FieldType = "volume"
)

// ExtractFieldValues extracts values from candlesticks based on the specified field
func ExtractFieldValues(candlesticks []hermesModels.CandleStick, field FieldType) []decimal.Decimal {
	values := make([]decimal.Decimal, len(candlesticks))
	for i, candle := range candlesticks {
		switch field {
		case FieldOpen:
			values[i] = candle.Open
		case FieldHigh:
			values[i] = candle.High
		case FieldLow:
			values[i] = candle.Low
		case FieldClose:
			values[i] = candle.Close
		case FieldVolume:
			values[i] = candle.Volume
		default:
			values[i] = candle.Close // Default to close price
		}
	}
	return values
}

func BuildParameters(params any) ([]*pb.Parameter, error) {
	t := reflect.TypeOf(params)
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return nil, nil
	}

	defs := []*pb.Parameter{}

	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)

		name := f.Tag.Get("json")
		defVal := f.Tag.Get("default")

		param := &pb.Parameter{
			Name: name,
		}

		// detect type
		switch f.Type.Kind() {
		case reflect.Int, reflect.Int32, reflect.Int64:
			param.Type = pb.ParameterType_PARAMETER_INT
			if defVal != "" {
				if v, err := strconv.Atoi(defVal); err == nil {
					param.Default = &pb.Parameter_DefaultInt{DefaultInt: int32(v)}
				}
			}
		case reflect.Float32, reflect.Float64:
			param.Type = pb.ParameterType_PARAMETER_FLOAT
			if defVal != "" {
				if v, err := strconv.ParseFloat(defVal, 64); err == nil {
					param.Default = &pb.Parameter_DefaultFloat{DefaultFloat: v}
				}
			}
		case reflect.Bool:
			param.Type = pb.ParameterType_PARAMETER_BOOL
			if defVal != "" {
				if v, err := strconv.ParseBool(defVal); err == nil {
					param.Default = &pb.Parameter_DefaultBool{DefaultBool: v}
				}
			}
		case reflect.String:
			param.Type = pb.ParameterType_PARAMETER_SELECT // or PARAMETER_STRING if you add it
			param.Default = &pb.Parameter_DefaultString{DefaultString: defVal}
		}

		// numeric constraints
		minTag, maxTag, stepTag := f.Tag.Get("min"), f.Tag.Get("max"), f.Tag.Get("step")
		if minTag != "" || maxTag != "" || stepTag != "" {
			nc := &pb.NumericConstraints{}
			if minTag != "" {
				if v, err := strconv.ParseFloat(minTag, 64); err == nil {
					nc.Min = *proto.Float64(v)
				}
			}
			if maxTag != "" {
				if v, err := strconv.ParseFloat(maxTag, 64); err == nil {
					nc.Max = *proto.Float64(v)
				}
			}
			if stepTag != "" {
				if v, err := strconv.ParseFloat(stepTag, 64); err == nil {
					nc.Step = *proto.Float64(v)
				}
			}
			param.Numeric = nc
		}

		defs = append(defs, param)
	}

	return defs, nil
}

// ValidateIndicatorParams performs common validation for indicator parameters
// It validates the struct and casts to the expected type
func ValidateIndicatorParams[T any](parameters any) (T, error) {
	var result T

	// Validate struct
	validate := validator.New()
	if err := validate.Struct(parameters); err != nil {
		return result, err
	}

	// Cast to expected type
	params, ok := parameters.(T)
	if !ok {
		return result, pkg.ErrInvalidParameters
	}

	return params, nil
}
