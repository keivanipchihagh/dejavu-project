package api

import (
	"context"
	"time"

	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/samber/lo"
	"google.golang.org/protobuf/types/known/emptypb"
)

const strategyCacheTTL = 1 * time.Hour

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

// strategyToProto converts strategy model to proto (full)
func strategyToProto(strategy *models.Strategy) *pb.Strategy {
	proto := &pb.Strategy{
		Id:      strategy.Id,
		Name:    strategy.Name,
		Acronym: strategy.Acronym,
	}
	if strategy.Description != "" {
		proto.Description = strategy.Description
	}
	if strategy.Category != "" {
		proto.Category = strategy.Category
	}
	if strategy.Tags != nil {
		proto.Tags = strategy.Tags
	}
	if strategy.Parameters != nil {
		proto.Parameters = parametersToProto(strategy.Parameters)
	}
	return proto
}

// strategiesToProto converts strategy models to proto (summary: Id, Name, Acronym only)
func strategiesToProto(strategies []models.Strategy) []*pb.Strategy {
	if strategies == nil {
		return []*pb.Strategy{}
	}
	return lo.Map(strategies, func(s models.Strategy, _ int) *pb.Strategy {
		return &pb.Strategy{Id: s.Id, Name: s.Name, Acronym: s.Acronym}
	})
}

// ListStrategies returns a list of strategies with Id, Name, and Acronym only
func (s *Server) ListStrategies(ctx context.Context, req *emptypb.Empty) (*pb.ListStrategiesResponse, error) {
	key := s.cacheKey("strategies")
	var resp pb.ListStrategiesResponse
	if s.cacheGet(ctx, key, &resp) {
		return &resp, nil
	}

	strategies, err := s.handler.ListStrategies(ctx)
	if err != nil {
		return nil, err
	}

	resp = pb.ListStrategiesResponse{Strategies: strategiesToProto(strategies)}
	s.cacheSet(ctx, key, &resp, strategyCacheTTL)
	return &resp, nil
}

// GetStrategy returns a strategy by id
func (s *Server) GetStrategy(ctx context.Context, req *pb.GetStrategyRequest) (*pb.GetStrategyResponse, error) {
	key := s.cacheKey("strategy", req.Id)
	var resp pb.GetStrategyResponse
	if s.cacheGet(ctx, key, &resp) {
		return &resp, nil
	}

	strategy, err := s.handler.GetStrategy(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	resp = pb.GetStrategyResponse{Strategy: strategyToProto(strategy)}
	s.cacheSet(ctx, key, &resp, strategyCacheTTL)
	return &resp, nil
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
