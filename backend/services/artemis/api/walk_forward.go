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

const walkForwardCacheTTL = 60 * time.Second

// walkForwardModeProtoToModel maps the proto enum to the model string.
// Unknown / unspecified resolves to rolling — the handler also
// validates so a sneaky default doesn't cause silent surprises.
func walkForwardModeProtoToModel(m pb.WalkForwardMode) models.WalkForwardMode {
	switch m {
	case pb.WalkForwardMode_WALK_FORWARD_MODE_ANCHORED:
		return models.WalkForwardModeAnchored
	default:
		return models.WalkForwardModeRolling
	}
}

func walkForwardModeModelToProto(m models.WalkForwardMode) pb.WalkForwardMode {
	switch m {
	case models.WalkForwardModeAnchored:
		return pb.WalkForwardMode_WALK_FORWARD_MODE_ANCHORED
	default:
		return pb.WalkForwardMode_WALK_FORWARD_MODE_ROLLING
	}
}

func walkForwardConfigProtoToModel(c *pb.WalkForwardConfig) models.WalkForwardConfig {
	if c == nil {
		return models.WalkForwardConfig{}
	}
	return models.WalkForwardConfig{
		IsWindowSeconds:  c.IsWindowSeconds,
		OosWindowSeconds: c.OosWindowSeconds,
		StepSeconds:      c.StepSeconds,
		Mode:             walkForwardModeProtoToModel(c.Mode),
	}
}

func walkForwardConfigModelToProto(c models.WalkForwardConfig) *pb.WalkForwardConfig {
	return &pb.WalkForwardConfig{
		IsWindowSeconds:  c.IsWindowSeconds,
		OosWindowSeconds: c.OosWindowSeconds,
		StepSeconds:      c.StepSeconds,
		Mode:             walkForwardModeModelToProto(c.Mode),
	}
}

func walkForwardSegmentModelToProto(s *models.WalkForwardSegment) *pb.WalkForwardSegment {
	if s == nil {
		return nil
	}
	return &pb.WalkForwardSegment{
		IsFrom:                s.IsFrom,
		IsTo:                  s.IsTo,
		OosFrom:               s.OosFrom,
		OosTo:                 s.OosTo,
		InSampleOptimization:  optimizationModelToProto(&s.InSampleOptimization),
		OutOfSampleBacktest:   backtestModelToProto(&s.OutOfSampleBacktest),
	}
}

func walkForwardModelToProto(wf *models.WalkForward) *pb.WalkForward {
	if wf == nil {
		return nil
	}
	segments := make([]*pb.WalkForwardSegment, 0, len(wf.Segments))
	for i := range wf.Segments {
		segments = append(segments, walkForwardSegmentModelToProto(&wf.Segments[i]))
	}
	return &pb.WalkForward{
		Id:                  wf.Id,
		Strategy:            strategyModelToProto(&wf.Strategy),
		CreatedAt:           wf.CreatedAt.Unix(),
		CandlestickSelector: candlestickSelectorModelToProto(wf.CandlestickSelector),
		Config:              walkForwardConfigModelToProto(wf.Config),
		SampleRate:          wf.SampleRate,
		Segments:            segments,
	}
}

func walkForwardModelsToProto(wfs []models.WalkForward) []*pb.WalkForward {
	if wfs == nil {
		return []*pb.WalkForward{}
	}
	return lo.Map(wfs, func(wf models.WalkForward, _ int) *pb.WalkForward {
		return walkForwardModelToProto(&wf)
	})
}

// RunWalkForward runs a walk-forward analysis under the authenticated user.
func (s *Server) RunWalkForward(ctx context.Context, req *pb.RunWalkForwardRequest) (*pb.RunWalkForwardResponse, error) {
	userId, _ := jwt.GetUserIdFromContext(ctx)
	backtestParameters := backtestParametersProtoToModel(req.BacktestParameters)
	if err := backtestParameters.Validate(); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	cfg := walkForwardConfigProtoToModel(req.Config)
	wf, err := s.handler.RunWalkForward(ctx, userId, req.StrategyId, req.Parameters, backtestParameters, req.CandlestickSelector, cfg, req.SampleRate)
	if err != nil {
		// Pass typed validation/no-segments errors straight through;
		// anything else is bucketed as internal so we don't leak.
		if status.Code(err) == codes.InvalidArgument || status.Code(err) == codes.NotFound {
			return nil, err
		}
		s.logger.WithField("error", err).Error("walk-forward run failed")
		return nil, pkg.InternalError
	}

	s.cacheDelete(ctx, s.userCacheKey(userId, "walk-forwards"))
	return &pb.RunWalkForwardResponse{WalkForward: walkForwardModelToProto(wf)}, nil
}

// ListWalkForwards returns the authenticated user's walk-forward runs.
func (s *Server) ListWalkForwards(ctx context.Context, _ *emptypb.Empty) (*pb.ListWalkForwardsResponse, error) {
	userId, _ := jwt.GetUserIdFromContext(ctx)
	key := s.userCacheKey(userId, "walk-forwards")
	var resp pb.ListWalkForwardsResponse
	if s.cacheGet(ctx, key, &resp) {
		return &resp, nil
	}

	wfs, err := s.handler.ListWalkForwards(ctx, userId)
	if err != nil {
		s.logger.WithField("error", err).Error("walk-forward list failed")
		return nil, pkg.InternalError
	}
	resp = pb.ListWalkForwardsResponse{WalkForwards: walkForwardModelsToProto(wfs)}
	s.cacheSet(ctx, key, &resp, walkForwardCacheTTL)
	return &resp, nil
}

// GetWalkForward returns a walk-forward owned by the authenticated user.
func (s *Server) GetWalkForward(ctx context.Context, req *pb.GetWalkForwardRequest) (*pb.GetWalkForwardResponse, error) {
	userId, _ := jwt.GetUserIdFromContext(ctx)
	key := s.userCacheKey(userId, "walk-forward", fmt.Sprint(req.Id))
	var resp pb.GetWalkForwardResponse
	if s.cacheGet(ctx, key, &resp) {
		return &resp, nil
	}

	wf, err := s.handler.GetWalkForward(ctx, req.Id, userId)
	if err != nil {
		s.logger.WithField("error", err).Error("walk-forward get failed")
		return nil, pkg.InternalError
	}
	resp = pb.GetWalkForwardResponse{WalkForward: walkForwardModelToProto(wf)}
	s.cacheSet(ctx, key, &resp, walkForwardCacheTTL)
	return &resp, nil
}

// DeleteWalkForward deletes a walk-forward owned by the authenticated user.
func (s *Server) DeleteWalkForward(ctx context.Context, req *pb.DeleteWalkForwardRequest) (*emptypb.Empty, error) {
	userId, _ := jwt.GetUserIdFromContext(ctx)
	if err := s.handler.DeleteWalkForward(ctx, req.Id, userId); err != nil {
		s.logger.WithField("error", err).Error("walk-forward delete failed")
		return nil, pkg.InternalError
	}
	s.cacheDelete(ctx, s.userCacheKey(userId, "walk-forward", fmt.Sprint(req.Id)))
	s.cacheDelete(ctx, s.userCacheKey(userId, "walk-forwards"))
	return &emptypb.Empty{}, nil
}
