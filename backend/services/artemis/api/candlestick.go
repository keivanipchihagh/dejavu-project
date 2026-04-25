package api

import (
	"context"
	"time"

	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/samber/lo"
)

// candlestickToProto converts candlestick model to proto
func candlestickToProto(candlestick models.CandleStick) *pb.Candlestick {
	return &pb.Candlestick{
		Timestamp: candlestick.Timestamp.Unix(),
		BrokerId:  candlestick.BrokerId,
		SymbolId:  candlestick.SymbolId,
		Interval:  candlestick.Interval,
		Open:      candlestick.Open,
		High:      candlestick.High,
		Low:       candlestick.Low,
		Close:     candlestick.Close,
		Volume:    candlestick.Volume,
	}
}

// candlesticksToProto converts candlestick models to proto
func candlesticksToProto(candlesticks []models.CandleStick) []*pb.Candlestick {
	if candlesticks == nil {
		return []*pb.Candlestick{}
	}
	return lo.Map(candlesticks, func(candlestick models.CandleStick, _ int) *pb.Candlestick {
		return candlestickToProto(candlestick)
	})
}

// candlestickToModel converts candlestick proto to model
func candlestickToModel(candlestick *pb.Candlestick) models.CandleStick {
	return models.CandleStick{
		Timestamp: time.Unix(candlestick.Timestamp, 0),
		BrokerId:  candlestick.BrokerId,
		SymbolId:  candlestick.SymbolId,
		Interval:  candlestick.Interval,
		Open:      candlestick.Open,
		High:      candlestick.High,
		Low:       candlestick.Low,
		Close:     candlestick.Close,
		Volume:    candlestick.Volume,
	}
}

// candlesticksToModels converts candlestick protos to models
func candlesticksToModels(candlesticks []*pb.Candlestick) []models.CandleStick {
	if candlesticks == nil {
		return []models.CandleStick{}
	}
	return lo.Map(candlesticks, func(candlestick *pb.Candlestick, _ int) models.CandleStick {
		return candlestickToModel(candlestick)
	})
}

// ListCandlesticks returns a list of candlesticks
func (s *Server) ListCandlesticks(ctx context.Context, req *pb.ListCandlesticksRequest) (*pb.ListCandlesticksResponse, error) {
	candlesticks, err := s.handler.ListCandlesticks(ctx, req.CandlestickSelector)
	if err != nil {
		s.logger.WithError(err).Error("Failed to get candlesticks")
		return nil, err
	}
	return &pb.ListCandlesticksResponse{
		Candlesticks: candlesticksToProto(candlesticks),
	}, nil
}
