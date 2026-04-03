package api

import (
	"context"

	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/samber/lo"
	"google.golang.org/protobuf/types/known/emptypb"
)

// signalToProto converts signal model to proto
func signalToProto(signal models.Signal) *pb.Signal {
	return &pb.Signal{
		Id:        signal.Id.String(),
		Side:      pb.SignalSide(signal.Side),
		Timestamp: signal.Timestamp.Unix(),
	}
}

// signalsToProto converts signal models to proto
func signalsToProto(signals []models.Signal) []*pb.Signal {
	if signals == nil {
		return []*pb.Signal{}
	}
	return lo.Map(signals, func(signal models.Signal, _ int) *pb.Signal {
		return signalToProto(signal)
	})
}

// strategyToProto converts strategy model to proto
func strategyToProto(strategy *models.Strategy) *pb.Strategy {
	return &pb.Strategy{
		Id:          strategy.Id,
		Name:        strategy.Name,
		Acronym:     strategy.Acronym,
		Description: strategy.Description,
		Category:    strategy.Category,
		Tags:        strategy.Tags,
		Parameters:  parametersToProto(strategy.Parameters),
	}
}

// strategiesToProto converts strategy models to proto
func strategiesToProto(strategies []models.Strategy) []*pb.Strategy {
	if strategies == nil {
		return []*pb.Strategy{}
	}
	return lo.Map(strategies, func(strategy models.Strategy, _ int) *pb.Strategy {
		return strategyToProto(&strategy)
	})
}

// ListStrategies returns a list of strategies
func (s *Server) ListStrategies(ctx context.Context, req *emptypb.Empty) (*pb.ListStrategiesResponse, error) {
	strategies, err := s.handler.ListStrategies(ctx)
	if err != nil {
		return nil, err
	}
	return &pb.ListStrategiesResponse{
		Strategies: strategiesToProto(strategies),
	}, nil
}

// RunStrategy runs a strategy
func (s *Server) RunStrategy(ctx context.Context, req *pb.RunStrategyRequest) (*pb.RunStrategyResponse, error) {
	candlesticks := candlesticksToModels(req.Candlesticks)
	signals, err := s.handler.RunStrategy(ctx, req.Id, req.Parameters, candlesticks)
	if err != nil {
		return nil, err
	}
	return &pb.RunStrategyResponse{
		Signals: signalsToProto(signals),
	}, nil
}
