package api

import (
	"context"

	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/google/uuid"
	"github.com/samber/lo"
	"google.golang.org/protobuf/types/known/emptypb"
)

// backtestParametersToModel converts backtest parameters proto to model
func backtestParametersToModel(backtestParameters *pb.BacktestParameters) models.BacktestParameters {
	return models.BacktestParameters{
		Capital:       backtestParameters.Capital,
		CommissionPtc: backtestParameters.CommissionPtc,
	}
}

// backtestParametersToProto converts backtest parameters model to proto
func backtestParametersToProto(backtestParameters models.BacktestParameters) *pb.BacktestParameters {
	return &pb.BacktestParameters{
		Capital:       backtestParameters.Capital,
		CommissionPtc: backtestParameters.CommissionPtc,
	}
}

// backtestToProto converts backtest model to proto
func backtestToProto(backtest *models.Backtest) *pb.Backtest {
	if backtest == nil {
		return &pb.Backtest{}
	}

	var candlesticks []*pb.Candlestick
	for _, candlestick := range backtest.Candlesticks {
		candlesticks = append(candlesticks, candlestickToProto(candlestick))
	}

	return &pb.Backtest{
		Id:                 backtest.Id.String(),
		Candlesticks:       candlesticks,
		BacktestParameters: backtestParametersToProto(backtest.Parameters),
		CreatedAt:          backtest.CreatedAt.Unix(),
	}
}

// backtestsToProto converts backtest models to proto
func backtestsToProto(backtests []models.Backtest) []*pb.Backtest {
	if backtests == nil {
		return []*pb.Backtest{}
	}
	return lo.Map(backtests, func(backtest models.Backtest, _ int) *pb.Backtest {
		return backtestToProto(&backtest)
	})
}

// RunBacktest runs a backtest
func (s *Server) RunBacktest(ctx context.Context, req *pb.RunBacktestRequest) (*pb.RunBacktestResponse, error) {
	candlesticks := candlesticksToModels(req.Candlesticks)
	backtestParmaters := backtestParametersToModel(req.BacktestParameters)
	backtest, err := s.handler.RunBacktest(ctx, req.StrategyId, req.Parameters, backtestParmaters, candlesticks)
	if err != nil {
		return nil, err
	}
	return &pb.RunBacktestResponse{
		Backtest: backtestToProto(backtest),
	}, nil
}

// GetBacktest returns a backtest
func (s *Server) GetBacktest(ctx context.Context, req *pb.GetBacktestRequest) (*pb.GetBacktestResponse, error) {
	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, pkg.ErrBacktestInvalidId
	}
	backtest, err := s.handler.GetBacktest(ctx, id)
	if err != nil {
		return nil, err
	}
	return &pb.GetBacktestResponse{
		Backtest: backtestToProto(backtest),
	}, nil
}

// ListBacktests returns a list of backtests
func (s *Server) ListBacktests(ctx context.Context, req *emptypb.Empty) (*pb.ListBacktestsResponse, error) {
	backtests, err := s.handler.ListBacktests(ctx)
	if err != nil {
		return nil, err
	}
	return &pb.ListBacktestsResponse{
		Backtests: backtestsToProto(backtests),
	}, nil
}
