package api

import (
	"context"

	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/samber/lo"
	"google.golang.org/protobuf/types/known/emptypb"
)

// intervalToProto converts interval model to proto
func intervalToProto(interval *models.Interval) *pb.Interval {
	if interval == nil {
		return &pb.Interval{}
	}
	return &pb.Interval{
		Id:      interval.Id,
		Name:    interval.Name,
		Seconds: interval.Seconds,
	}
}

// intervalsToProto converts interval models to proto
func intervalsToProto(intervals []models.Interval) []*pb.Interval {
	if intervals == nil {
		return []*pb.Interval{}
	}
	return lo.Map(intervals, func(interval models.Interval, _ int) *pb.Interval {
		return intervalToProto(&interval)
	})
}

// ListIntervals returns a list of symbols
func (s *Server) ListIntervals(ctx context.Context, req *emptypb.Empty) (*pb.ListIntervalsResponse, error) {
	intervals, err := s.handler.ListIntervals(ctx)
	if err != nil {
		return nil, err
	}
	return &pb.ListIntervalsResponse{
		Intervals: intervalsToProto(intervals),
	}, nil
}
