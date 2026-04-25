package api

import (
	"context"
	"time"

	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/google/uuid"
	"github.com/samber/lo"
	"google.golang.org/protobuf/types/known/emptypb"
)

const optimizationCacheTTL = 60 * time.Second

// optimizationToProto converts optimization model to proto
func optimizationToProto(optimization *models.Optimization) *pb.Optimization {
	var backtests []*pb.Backtest
	for _, backtest := range optimization.Backtests {
		backtests = append(backtests, backtestToProto(&backtest))
	}
	return &pb.Optimization{
		Id:        optimization.Id.String(),
		Strategy:  strategyToProto(&optimization.Strategy),
		Backtests: backtests,
		CreatedAt: optimization.CreatedAt.Unix(),
	}
}

// optimizationsToProto converts optimization models to proto
func optimizationsToProto(optimizations []models.Optimization) []*pb.Optimization {
	if optimizations == nil {
		return []*pb.Optimization{}
	}
	return lo.Map(optimizations, func(optimization models.Optimization, _ int) *pb.Optimization {
		return optimizationToProto(&optimization)
	})
}

// RunOptimization runs an optimization
func (s *Server) RunOptimization(ctx context.Context, req *pb.RunOptimizationRequest) (*pb.RunOptimizationResponse, error) {
	candlesticks := candlesticksToModels(req.Candlesticks)
	backtestParmaters := backtestParametersToModel(req.BacktestParameters)
	optimization, err := s.handler.RunOptimization(ctx, req.StrategyId, req.Parameters, backtestParmaters, candlesticks)
	if err != nil {
		return nil, err
	}

	s.cacheDelete(ctx, s.cacheKey("optimizations"))
	return &pb.RunOptimizationResponse{
		Optimization: optimizationToProto(optimization),
	}, nil
}

// ListOptimizations returns a list of optimizations
func (s *Server) ListOptimizations(ctx context.Context, req *emptypb.Empty) (*pb.ListOptimizationsResponse, error) {
	key := s.cacheKey("optimizations")
	var resp pb.ListOptimizationsResponse
	if s.cacheGet(ctx, key, &resp) {
		return &resp, nil
	}

	optimizations, err := s.handler.ListOptimizations(ctx)
	if err != nil {
		return nil, err
	}

	resp = pb.ListOptimizationsResponse{Optimizations: optimizationsToProto(optimizations)}
	s.cacheSet(ctx, key, &resp, optimizationCacheTTL)
	return &resp, nil
}

// DeleteOptimization deletes an optimization
func (s *Server) DeleteOptimization(ctx context.Context, req *pb.DeleteOptimizationRequest) (*emptypb.Empty, error) {
	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, pkg.ErrOptimizationInvalidId
	}

	if err := s.handler.DeleteOptimization(ctx, id); err != nil {
		return nil, err
	}

	s.cacheDelete(ctx, s.cacheKey("optimization", req.Id))
	s.cacheDelete(ctx, s.cacheKey("optimizations"))
	return &emptypb.Empty{}, nil
}

// GetOptimization returns an optimization
func (s *Server) GetOptimization(ctx context.Context, req *pb.GetOptimizationRequest) (*pb.GetOptimizationResponse, error) {
	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, pkg.ErrOptimizationInvalidId
	}

	key := s.cacheKey("optimization", req.Id)
	var resp pb.GetOptimizationResponse
	if s.cacheGet(ctx, key, &resp) {
		return &resp, nil
	}

	optimization, err := s.handler.GetOptimization(ctx, id)
	if err != nil {
		return nil, err
	}

	resp = pb.GetOptimizationResponse{Optimization: optimizationToProto(optimization)}
	s.cacheSet(ctx, key, &resp, optimizationCacheTTL)
	return &resp, nil
}
