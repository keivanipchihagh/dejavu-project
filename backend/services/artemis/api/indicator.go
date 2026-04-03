package api

import (
	"context"

	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/samber/lo"
	"google.golang.org/protobuf/types/known/emptypb"
)

// converts list of floats to proto
func ValuesToProto(values []float64) *pb.Series {
	return &pb.Series{
		Values: values,
	}
}

// parameterToProto converts a model ParameterField to proto Parameter
func parameterToProto(p models.ParameterField) *pb.Parameter {
	param := &pb.Parameter{
		Name:    p.Name,
		Options: p.Options,
	}

	switch p.Type {
	case models.ParameterTypeInt:
		param.Type = pb.ParameterType_PARAMETER_INT
		if v, ok := p.Default.(int); ok {
			param.Default = &pb.Parameter_DefaultInt{DefaultInt: int32(v)}
		}
	case models.ParameterTypeFloat:
		param.Type = pb.ParameterType_PARAMETER_FLOAT
		if v, ok := p.Default.(float64); ok {
			param.Default = &pb.Parameter_DefaultFloat{DefaultFloat: v}
		}
	case models.ParameterTypeBool:
		param.Type = pb.ParameterType_PARAMETER_BOOL
		if v, ok := p.Default.(bool); ok {
			param.Default = &pb.Parameter_DefaultBool{DefaultBool: v}
		}
	case models.ParameterTypeSelect:
		param.Type = pb.ParameterType_PARAMETER_SELECT
		if v, ok := p.Default.(string); ok {
			param.Default = &pb.Parameter_DefaultString{DefaultString: v}
		}
	}

	if p.Numeric != nil {
		param.Numeric = &pb.NumericConstraints{
			Min:  p.Numeric.Min,
			Max:  p.Numeric.Max,
			Step: p.Numeric.Step,
		}
	}

	return param
}

// parametersToProto converts model ParameterFields to proto Parameters
func parametersToProto(params []models.ParameterField) []*pb.Parameter {
	if params == nil {
		return nil
	}
	return lo.Map(params, func(p models.ParameterField, _ int) *pb.Parameter {
		return parameterToProto(p)
	})
}

// indicatorToProto converts indicator model to proto
func indicatorToProto(indicator *models.Indicator) *pb.Indicator {
	return &pb.Indicator{
		Id:          indicator.Id,
		Name:        indicator.Name,
		Acronym:     indicator.Acronym,
		Description: indicator.Description,
		Category:    indicator.Category,
		Tags:        indicator.Tags,
		Parameters:  parametersToProto(indicator.Parameters),
	}
}

// indicatorsToProto converts indicator models to proto
func indicatorsToProto(indicators []models.Indicator) []*pb.Indicator {
	if indicators == nil {
		return []*pb.Indicator{}
	}
	return lo.Map(indicators, func(indicator models.Indicator, _ int) *pb.Indicator {
		return indicatorToProto(&indicator)
	})
}

// ListIndicators returns a list of indicators
func (s *Server) ListIndicators(ctx context.Context, req *emptypb.Empty) (*pb.ListIndicatorsResponse, error) {
	indicators, err := s.handler.ListIndicators(ctx)
	if err != nil {
		return nil, err
	}
	return &pb.ListIndicatorsResponse{
		Indicators: indicatorsToProto(indicators),
	}, nil
}

// RunIndicator runs an indicator
func (s *Server) RunIndicator(ctx context.Context, req *pb.RunIndicatorRequest) (*pb.RunIndicatorResponse, error) {
	candlesticks := candlesticksToModels(req.Candlesticks)
	valuesMap, err := s.handler.RunIndicator(ctx, req.Id, req.Parameters, candlesticks)
	if err != nil {
		return nil, err
	}

	outputs := make(map[string]*pb.Series)
	for key, values := range valuesMap {
		valuesProto := ValuesToProto(values)
		outputs[key] = valuesProto
	}

	return &pb.RunIndicatorResponse{
		Outputs: outputs,
	}, nil
}
