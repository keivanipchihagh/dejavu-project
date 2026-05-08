package api

import (
	"context"
	"fmt"
	"time"

	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/samber/lo"
)

// candlestickCacheTTL is intentionally shorter than the 1m minimum interval —
// the goal is burst absorption (multiple alerts hitting the same candle window
// within seconds), not full-interval deduplication.
const candlestickCacheTTL = 30 * time.Second

// candlestickModelToProto converts candlestick model to proto
func candlestickModelToProto(candlestick models.CandleStick) *pb.Candlestick {
	return &pb.Candlestick{
		Timestamp: candlestick.Timestamp.Unix(),
		BrokerId:  candlestick.BrokerId,
		MarketId:  candlestick.MarketId,
		TimeframeId: candlestick.TimeframeId,
		Open:      candlestick.Open,
		High:      candlestick.High,
		Low:       candlestick.Low,
		Close:     candlestick.Close,
		Volume:    candlestick.Volume,
	}
}

// candlestickModelsToProto converts candlestick models to proto
func candlestickModelsToProto(candlesticks []models.CandleStick) []*pb.Candlestick {
	if candlesticks == nil {
		return []*pb.Candlestick{}
	}
	return lo.Map(candlesticks, func(candlestick models.CandleStick, _ int) *pb.Candlestick {
		return candlestickModelToProto(candlestick)
	})
}

// candlestickProtoToModel converts candlestick proto to model
func candlestickProtoToModel(candlestick *pb.Candlestick) models.CandleStick {
	return models.CandleStick{
		Timestamp: time.Unix(candlestick.Timestamp, 0),
		BrokerId:  candlestick.BrokerId,
		MarketId:  candlestick.MarketId,
		TimeframeId: candlestick.TimeframeId,
		Open:      candlestick.Open,
		High:      candlestick.High,
		Low:       candlestick.Low,
		Close:     candlestick.Close,
		Volume:    candlestick.Volume,
	}
}

// candlestickProtosToModels converts candlestick protos to models
func candlestickProtosToModels(candlesticks []*pb.Candlestick) []models.CandleStick {
	if candlesticks == nil {
		return []models.CandleStick{}
	}
	return lo.Map(candlesticks, func(candlestick *pb.Candlestick, _ int) models.CandleStick {
		return candlestickProtoToModel(candlestick)
	})
}

// ListCandlesticks returns a list of candlesticks
func (s *Server) ListCandlesticks(ctx context.Context, req *pb.ListCandlesticksRequest) (*pb.ListCandlesticksResponse, error) {
	selector := req.CandlestickSelector
	key := s.cacheKey("candlesticks", fmt.Sprint(selector.BrokerId), fmt.Sprint(selector.MarketId), fmt.Sprint(selector.TimeframeId))
	var resp pb.ListCandlesticksResponse
	if s.cacheGet(ctx, key, &resp) {
		return &resp, nil
	}

	candlesticks, err := s.handler.ListCandlesticks(ctx, selector)
	if err != nil {
		s.logger.WithField("error", err).Error("candlestick list failed")
		return nil, pkg.InternalError
	}

	resp = pb.ListCandlesticksResponse{Candlesticks: candlestickModelsToProto(candlesticks)}
	s.cacheSet(ctx, key, &resp, candlestickCacheTTL)
	return &resp, nil
}

// CountCandlesticks returns the number of candles matching the selector.
func (s *Server) CountCandlesticks(ctx context.Context, req *pb.CountCandlesticksRequest) (*pb.CountCandlesticksResponse, error) {
	selector := req.CandlestickSelector
	key := s.cacheKey("candlesticks", "count",
		fmt.Sprint(selector.BrokerId),
		fmt.Sprint(selector.MarketId),
		fmt.Sprint(selector.TimeframeId),
		fmt.Sprint(selector.From),
		fmt.Sprint(selector.To),
	)
	var resp pb.CountCandlesticksResponse
	if s.cacheGet(ctx, key, &resp) {
		return &resp, nil
	}

	count, err := s.handler.CountCandlesticks(ctx, selector)
	if err != nil {
		s.logger.WithField("error", err).Error("candlestick count failed")
		return nil, pkg.InternalError
	}

	resp = pb.CountCandlesticksResponse{Count: count}
	s.cacheSet(ctx, key, &resp, candlestickCacheTTL)
	return &resp, nil
}
