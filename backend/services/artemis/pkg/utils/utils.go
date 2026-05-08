package utils

import (
	"encoding/json"
	"reflect"
	"strconv"

	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/go-playground/validator/v10"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/types/known/structpb"
)

// ParseParameters decodes a proto Struct into T, applying struct-tag defaults
// for any field not present in the incoming JSON.
func ParseParameters[T any](reqParams *structpb.Struct) (T, error) {
	var result T

	// Prime result with defaults from struct tags so missing fields get their
	// default values rather than the Go zero value.
	applyDefaults(reflect.ValueOf(&result).Elem())

	data, err := protojson.Marshal(reqParams)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(data, &result)
	return result, err
}

// applyDefaults walks a struct value and fills zero-value fields using the
// "default" struct tag.
func applyDefaults(v reflect.Value) {
	t := v.Type()
	for i := range t.NumField() {
		f := t.Field(i)
		fv := v.Field(i)
		if f.Anonymous && fv.Kind() == reflect.Struct {
			applyDefaults(fv)
			continue
		}
		def := f.Tag.Get("default")
		if def == "" || !fv.IsZero() {
			continue
		}
		switch fv.Kind() {
		case reflect.String:
			fv.SetString(def)
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			if n, err := strconv.ParseInt(def, 10, 64); err == nil {
				fv.SetInt(n)
			}
		case reflect.Float32, reflect.Float64:
			if n, err := strconv.ParseFloat(def, 64); err == nil {
				fv.SetFloat(n)
			}
		case reflect.Bool:
			if b, err := strconv.ParseBool(def); err == nil {
				fv.SetBool(b)
			}
		}
	}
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

// ExtractFieldValues extracts values from candlesticks based on the specified field.
func ExtractFieldValues(candlesticks []models.CandleStick, field FieldType) ([]float64, error) {
	values := make([]float64, len(candlesticks))
	for i, candle := range candlesticks {
		v, err := ExtractFieldValue(candle, field)
		if err != nil {
			return nil, err
		}
		values[i] = v
	}
	return values, nil
}

// ExtractFieldValue extracts a single value from a candlestick by field name.
func ExtractFieldValue(candle models.CandleStick, field FieldType) (float64, error) {
	switch field {
	case FieldOpen:
		return candle.Open, nil
	case FieldHigh:
		return candle.High, nil
	case FieldLow:
		return candle.Low, nil
	case FieldClose:
		return candle.Close, nil
	case FieldVolume:
		return candle.Volume, nil
	default:
		return 0, pkg.ErrInvalidParameters
	}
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

	for f := range t.Fields() {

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
					nc.Min = *new(v)
				}
			}
			if maxTag != "" {
				if v, err := strconv.ParseFloat(maxTag, 64); err == nil {
					nc.Max = *new(v)
				}
			}
			if stepTag != "" {
				if v, err := strconv.ParseFloat(stepTag, 64); err == nil {
					nc.Step = *new(v)
				}
			}
			param.Numeric = nc
		}

		defs = append(defs, param)
	}

	return defs, nil
}

// ValidateParameters performs common validation for indicator parameters
// It validates the struct and casts to the expected type
func ValidateParameters[T any](parameters any) (T, error) {
	var result T

	// Validate struct
	validate := validator.New()
	if err := validate.Struct(parameters); err != nil {
		return result, err
	}

	// Cast to expected type
	parsedParameters, ok := parameters.(T)
	if !ok {
		return result, pkg.ErrInvalidParameters
	}

	return parsedParameters, nil
}
