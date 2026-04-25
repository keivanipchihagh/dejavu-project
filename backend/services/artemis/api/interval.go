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

const intervalCacheTTL = 1 * time.Hour

// intervalModelToProto converts interval model to proto
func intervalModelToProto(interval *models.Interval) *pb.Interval {
	if interval == nil {
		return &pb.Interval{}
	}
	return &pb.Interval{
		Id:      interval.Id,
		Name:    interval.Name,
		Seconds: interval.Seconds,
	}
}

// intervalModelsToProto converts interval models to proto
func intervalModelsToProto(intervals []models.Interval) []*pb.Interval {
	if intervals == nil {
		return []*pb.Interval{}
	}
	return lo.Map(intervals, func(interval models.Interval, _ int) *pb.Interval {
		return intervalModelToProto(&interval)
	})
}

// ListIntervals returns a list of intervals
func (s *Server) ListIntervals(ctx context.Context, req *emptypb.Empty) (*pb.ListIntervalsResponse, error) {
	key := s.cacheKey("intervals")
	var resp pb.ListIntervalsResponse
	if s.cacheGet(ctx, key, &resp) {
		return &resp, nil
	}

	intervals, err := s.handler.ListIntervals(ctx)
	if err != nil {
		s.logger.Errorf("interval list failed: %s", err)
		return nil, pkg.InternalError
	}
	resp = pb.ListIntervalsResponse{Intervals: intervalModelsToProto(intervals)}
	s.cacheSet(ctx, key, &resp, intervalCacheTTL)
	return &resp, nil
}
