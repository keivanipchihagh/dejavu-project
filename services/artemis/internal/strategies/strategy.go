package strategies

import (
	"encoding/json"
	"reflect"
	"strconv"

	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/go-playground/validator/v10"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/structpb"
)

var Registry = map[string]LegacyStrategy{
	"rsi": &LegacyAdapter[RsiParams]{strategy: NewRsi()},
}

type BaseStrategy[T any] struct {
	Id          string
	Name        string
	Acronym     string
	Description string
	Category    string
	Tags        []string
}

// Generic strategy interface that allows specific output types
type Strategy[T any] interface {
	Metadata() models.Strategy
	ParseParams(*structpb.Struct) (any, error)
	Run(params any, candlesticks []hermesModels.CandleStick) ([]models.Signal, error)
}

// Legacy interface for backward compatibility
type LegacyStrategy interface {
	Metadata() models.Strategy
	ParseParams(*structpb.Struct) (any, error)
	Run(params any, candlesticks []hermesModels.CandleStick) ([]models.Signal, error)
}

// Adapter to convert generic strategies to legacy interface
type LegacyAdapter[T any] struct {
	strategy Strategy[T]
}

func (a *LegacyAdapter[T]) Metadata() models.Strategy {
	return a.strategy.Metadata()
}

func (a *LegacyAdapter[T]) ParseParams(s *structpb.Struct) (any, error) {
	return a.strategy.ParseParams(s)
}

func (a *LegacyAdapter[T]) Run(params any, candlesticks []hermesModels.CandleStick) ([]models.Signal, error) {
	return a.strategy.Run(params, candlesticks)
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

// ValidateStrategyParams performs common validation for strategy parameters
// It validates the struct and casts to the expected type
func ValidateStrategyParams[T any](parameters any) (T, error) {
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
