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

const timeframeCacheTTL = 1 * time.Hour

func timeframeModelToProto(t *models.Timeframe) *pb.Timeframe {
	if t == nil {
		return &pb.Timeframe{}
	}
	return &pb.Timeframe{
		Id:      t.Id,
		Acronym: t.Acronym,
		Name:    t.Name,
		Seconds: t.Seconds,
		Enabled: t.Enabled,
		Group:   t.Group,
	}
}

func timeframeModelsToProto(timeframes []models.Timeframe) []*pb.Timeframe {
	if timeframes == nil {
		return []*pb.Timeframe{}
	}
	return lo.Map(timeframes, func(t models.Timeframe, _ int) *pb.Timeframe {
		return timeframeModelToProto(&t)
	})
}

// ListTimeframes returns the catalog of enabled timeframes.
func (s *Server) ListTimeframes(ctx context.Context, req *emptypb.Empty) (*pb.ListTimeframesResponse, error) {
	key := s.cacheKey("timeframes")
	var resp pb.ListTimeframesResponse
	if s.cacheGet(ctx, key, &resp) {
		return &resp, nil
	}

	timeframes, err := s.handler.ListTimeframes(ctx)
	if err != nil {
		s.logger.WithField("error", err).Error("timeframe list failed")
		return nil, pkg.InternalError
	}
	resp = pb.ListTimeframesResponse{Timeframes: timeframeModelsToProto(timeframes)}
	s.cacheSet(ctx, key, &resp, timeframeCacheTTL)
	return &resp, nil
}
