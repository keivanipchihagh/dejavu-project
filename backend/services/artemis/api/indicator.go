package api

import (
	"context"
	"time"

	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/samber/lo"
	"google.golang.org/protobuf/types/known/emptypb"
)

const indicatorCacheTTL = 1 * time.Hour

// valuesToProto converts a list of floats to proto Series
func valuesToProto(values []float64) *pb.Series {
	return &pb.Series{
		Values: values,
	}
}

// parameterModelToProto converts a model ParameterField to proto Parameter
func parameterModelToProto(p models.ParameterField) *pb.Parameter {
	param := &pb.Parameter{
		Name:    p.Name,
		Options: p.Options,
	}

	switch p.Type {
	case models.ParameterTypeInt:
		param.Type = pb.ParameterType_PARAMETER_INT
		// Default arrives as `any`; JSON round-trips turn integers into
		// float64, so accept both.
		switch v := p.Default.(type) {
		case int:
			param.Default = &pb.Parameter_DefaultInt{DefaultInt: int32(v)}
		case int32:
			param.Default = &pb.Parameter_DefaultInt{DefaultInt: v}
		case int64:
			param.Default = &pb.Parameter_DefaultInt{DefaultInt: int32(v)}
		case float64:
			param.Default = &pb.Parameter_DefaultInt{DefaultInt: int32(v)}
		}
	case models.ParameterTypeFloat:
		param.Type = pb.ParameterType_PARAMETER_FLOAT
		switch v := p.Default.(type) {
		case float64:
			param.Default = &pb.Parameter_DefaultFloat{DefaultFloat: v}
		case float32:
			param.Default = &pb.Parameter_DefaultFloat{DefaultFloat: float64(v)}
		case int:
			param.Default = &pb.Parameter_DefaultFloat{DefaultFloat: float64(v)}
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

// parameterModelsToProto converts model ParameterFields to proto Parameters
func parameterModelsToProto(params []models.ParameterField) []*pb.Parameter {
	if params == nil {
		return nil
	}
	return lo.Map(params, func(p models.ParameterField, _ int) *pb.Parameter {
		return parameterModelToProto(p)
	})
}

// indicatorModelToProto converts indicator model to proto (full)
func indicatorModelToProto(indicator *models.Indicator) *pb.Indicator {
	proto := &pb.Indicator{
		Id:      indicator.Id,
		Name:    indicator.Name,
		Acronym: indicator.Acronym,
	}
	if indicator.Description != "" {
		proto.Description = indicator.Description
	}
	if indicator.Category != "" {
		proto.Category = indicator.Category
	}
	if indicator.Tags != nil {
		proto.Tags = indicator.Tags
	}
	if indicator.Parameters != nil {
		proto.Parameters = parameterModelsToProto(indicator.Parameters)
	}
	return proto
}

// indicatorModelsToProto converts indicator models to proto (summary: Id, Name,
// Acronym, Category, Tags). Description and Parameters require a Get call.
func indicatorModelsToProto(indicators []models.Indicator) []*pb.Indicator {
	if indicators == nil {
		return []*pb.Indicator{}
	}
	return lo.Map(indicators, func(ind models.Indicator, _ int) *pb.Indicator {
		return &pb.Indicator{
			Id:       ind.Id,
			Name:     ind.Name,
			Acronym:  ind.Acronym,
			Category: ind.Category,
			Tags:     ind.Tags,
		}
	})
}

// ListIndicators returns a list of indicators with Id, Name, and Acronym only
func (s *Server) ListIndicators(ctx context.Context, req *emptypb.Empty) (*pb.ListIndicatorsResponse, error) {
	key := s.cacheKey("indicators")
	var resp pb.ListIndicatorsResponse
	if s.cacheGet(ctx, key, &resp) {
		return &resp, nil
	}

	indicators, err := s.handler.ListIndicators(ctx)
	if err != nil {
		s.logger.WithField("error", err).Error("indicator list failed")
		return nil, pkg.InternalError
	}

	resp = pb.ListIndicatorsResponse{Indicators: indicatorModelsToProto(indicators)}
	s.cacheSet(ctx, key, &resp, indicatorCacheTTL)
	return &resp, nil
}

// GetIndicator returns an indicator by id
func (s *Server) GetIndicator(ctx context.Context, req *pb.GetIndicatorRequest) (*pb.GetIndicatorResponse, error) {
	key := s.cacheKey("indicator", req.Id)
	var resp pb.GetIndicatorResponse
	if s.cacheGet(ctx, key, &resp) {
		return &resp, nil
	}

	indicator, err := s.handler.GetIndicator(ctx, req.Id)
	if err != nil {
		s.logger.WithField("error", err).Error("indicator get failed")
		return nil, pkg.InternalError
	}

	resp = pb.GetIndicatorResponse{Indicator: indicatorModelToProto(indicator)}
	s.cacheSet(ctx, key, &resp, indicatorCacheTTL)
	return &resp, nil
}

// RunIndicator runs an indicator
func (s *Server) RunIndicator(ctx context.Context, req *pb.RunIndicatorRequest) (*pb.RunIndicatorResponse, error) {
	candlesticks := candlestickProtosToModels(req.Candlesticks)
	valuesMap, err := s.handler.RunIndicator(ctx, req.Id, req.Parameters, candlesticks)
	if err != nil {
		s.logger.WithField("error", err).Error("indicator run failed")
		return nil, pkg.InternalError
	}

	outputs := make(map[string]*pb.Series)
	for key, values := range valuesMap {
		outputs[key] = valuesToProto(values)
	}

	return &pb.RunIndicatorResponse{
		Outputs: outputs,
	}, nil
}
