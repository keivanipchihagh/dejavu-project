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

// indicatorToProto converts indicator model to proto
func indicatorToProto(indicator *models.Indicator) *pb.Indicator {
	return &pb.Indicator{
		Id:          indicator.Id,
		Name:        indicator.Name,
		Acronym:     indicator.Acronym,
		Description: indicator.Description,
		Category:    indicator.Category,
		Tags:        indicator.Tags,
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
