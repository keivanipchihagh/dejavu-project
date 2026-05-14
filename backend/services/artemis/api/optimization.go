package api

import (
	"context"
	"fmt"
	"time"

	"github.com/dejavu-project/pkg/jwt"
	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/samber/lo"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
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
		Id:                  optimization.Id,
		Strategy:            strategyModelToProto(&optimization.Strategy),
		Backtests:           backtests,
		CreatedAt:           optimization.CreatedAt.Unix(),
		CandlestickSelector: candlestickSelectorModelToProto(optimization.CandlestickSelector),
		SampleRate:          optimization.SampleRate,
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

// RunOptimization runs an optimization under the authenticated user.
func (s *Server) RunOptimization(ctx context.Context, req *pb.RunOptimizationRequest) (*pb.RunOptimizationResponse, error) {
	userId, _ := jwt.GetUserIdFromContext(ctx)
	backtestParameters := backtestParametersProtoToModel(req.BacktestParameters)
	if err := backtestParameters.Validate(); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	optimization, err := s.handler.RunOptimization(ctx, userId, req.StrategyId, req.Parameters, backtestParameters, req.CandlestickSelector, req.SampleRate)
	if err != nil {
		s.logger.WithField("error", err).Error("optimization run failed")
		return nil, pkg.InternalError
	}

	s.cacheDelete(ctx, s.userCacheKey(userId, "optimizations"))
	return &pb.RunOptimizationResponse{
		Optimization: optimizationModelToProto(optimization),
	}, nil
}

// ListOptimizations returns the authenticated user's optimizations.
func (s *Server) ListOptimizations(ctx context.Context, req *emptypb.Empty) (*pb.ListOptimizationsResponse, error) {
	userId, _ := jwt.GetUserIdFromContext(ctx)
	key := s.userCacheKey(userId, "optimizations")
	var resp pb.ListOptimizationsResponse
	if s.cacheGet(ctx, key, &resp) {
		return &resp, nil
	}

	optimizations, err := s.handler.ListOptimizations(ctx, userId)
	if err != nil {
		s.logger.WithField("error", err).Error("optimization list failed")
		return nil, pkg.InternalError
	}

	resp = pb.ListOptimizationsResponse{Optimizations: optimizationModelsToProto(optimizations)}
	s.cacheSet(ctx, key, &resp, optimizationCacheTTL)
	return &resp, nil
}

// DeleteOptimization deletes the user's optimization by id.
func (s *Server) DeleteOptimization(ctx context.Context, req *pb.DeleteOptimizationRequest) (*emptypb.Empty, error) {
	userId, _ := jwt.GetUserIdFromContext(ctx)
	if err := s.handler.DeleteOptimization(ctx, req.Id, userId); err != nil {
		s.logger.WithField("error", err).Error("optimization delete failed")
		return nil, pkg.InternalError
	}
	s.cacheDelete(ctx, s.userCacheKey(userId, "optimization", fmt.Sprint(req.Id)))
	s.cacheDelete(ctx, s.userCacheKey(userId, "optimizations"))
	return &emptypb.Empty{}, nil
}

// GetOptimization returns the user's optimization by id.
func (s *Server) GetOptimization(ctx context.Context, req *pb.GetOptimizationRequest) (*pb.GetOptimizationResponse, error) {
	userId, _ := jwt.GetUserIdFromContext(ctx)
	key := s.userCacheKey(userId, "optimization", fmt.Sprint(req.Id))
	var resp pb.GetOptimizationResponse
	if s.cacheGet(ctx, key, &resp) {
		return &resp, nil
	}

	optimization, err := s.handler.GetOptimization(ctx, req.Id, userId)
	if err != nil {
		s.logger.WithField("error", err).Error("optimization get failed")
		return nil, pkg.InternalError
	}

	resp = pb.GetOptimizationResponse{Optimization: optimizationModelToProto(optimization)}
	s.cacheSet(ctx, key, &resp, optimizationCacheTTL)
	return &resp, nil
}
