package api

import (
	"context"
	"time"

	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/samber/lo"
)

// candlestickModelToProto converts candlestick model to proto
func candlestickModelToProto(candlestick models.CandleStick) *pb.Candlestick {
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
		SymbolId:  candlestick.SymbolId,
		Interval:  candlestick.Interval,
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
	candlesticks, err := s.handler.ListCandlesticks(ctx, req.CandlestickSelector)
	if err != nil {
		s.logger.Errorf("candlestick list failed: %s", err)
		return nil, pkg.InternalError
	}
	return &pb.ListCandlesticksResponse{
		Candlesticks: candlestickModelsToProto(candlesticks),
	}, nil
}
