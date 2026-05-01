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

// optimizationModelToProto converts optimization model to proto
func optimizationModelToProto(optimization *models.Optimization) *pb.Optimization {
	var backtests []*pb.Backtest
	for _, backtest := range optimization.Backtests {
		backtests = append(backtests, backtestModelToProto(&backtest))
	}
	return &pb.Optimization{
		Id:        optimization.Id.String(),
		Strategy:  strategyModelToProto(&optimization.Strategy),
		Backtests: backtests,
		CreatedAt: optimization.CreatedAt.Unix(),
	}
}

// optimizationModelsToProto converts optimization models to proto
func optimizationModelsToProto(optimizations []models.Optimization) []*pb.Optimization {
	if optimizations == nil {
		return []*pb.Optimization{}
	}
	return lo.Map(optimizations, func(optimization models.Optimization, _ int) *pb.Optimization {
		return optimizationModelToProto(&optimization)
	})
}

// RunOptimization runs an optimization
func (s *Server) RunOptimization(ctx context.Context, req *pb.RunOptimizationRequest) (*pb.RunOptimizationResponse, error) {
	candlesticks := candlestickProtosToModels(req.Candlesticks)
	backtestParameters := backtestParametersProtoToModel(req.BacktestParameters)
	optimization, err := s.handler.RunOptimization(ctx, req.StrategyId, req.Parameters, backtestParameters, candlesticks)
	if err != nil {
		s.logger.WithField("error", err).Error("optimization run failed")
		return nil, pkg.InternalError
	}

	s.cacheDelete(ctx, s.cacheKey("optimizations"))
	return &pb.RunOptimizationResponse{
		Optimization: optimizationModelToProto(optimization),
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
		s.logger.WithField("error", err).Error("optimization list failed")
		return nil, pkg.InternalError
	}

	resp = pb.ListOptimizationsResponse{Optimizations: optimizationModelsToProto(optimizations)}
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
		s.logger.WithField("error", err).Error("optimization delete failed")
		return nil, pkg.InternalError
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
		s.logger.WithField("error", err).Error("optimization get failed")
		return nil, pkg.InternalError
	}

	resp = pb.GetOptimizationResponse{Optimization: optimizationModelToProto(optimization)}
	s.cacheSet(ctx, key, &resp, optimizationCacheTTL)
	return &resp, nil
}
