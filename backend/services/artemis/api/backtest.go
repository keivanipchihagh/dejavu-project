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

const backtestCacheTTL = 60 * time.Second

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
		Slippage:      backtestParameters.Slippage,
		RiskPerTrade:  backtestParameters.RiskPerTrade,
		Strategy:      strategyToProto(&backtestParameters.Strategy),
	}
}

// metricsToProto converts backtest metrics model to proto
func metricsToProto(m models.BacktestMetrics) *pb.BacktestMetrics {
	return &pb.BacktestMetrics{
		TotalTrades:   int32(m.TotalTrades),
		WinningTrades: int32(m.WinningTrades),
		LosingTrades:  int32(m.LosingTrades),
		WinRate:       m.WinRate,
		TotalPnl:      m.TotalPnL,
		TotalReturn:   m.TotalReturn,
		AvgTradePnl:   m.AvgTradePnL,
		ProfitFactor:  m.ProfitFactor,
		LargestWin:    m.LargestWin,
		LargestLoss:   m.LargestLoss,
		MaxDrawdown:   m.MaxDrawdown,
	}
}

// orderToProto converts order model to proto
func orderToProto(order models.Order) *pb.Order {
	o := &pb.Order{
		Id:        order.Id.String(),
		Side:      pb.OrderSide(order.Side + 1),
		Type:      pb.OrderType(order.Type + 1),
		Status:    pb.OrderStatus(order.Status + 1),
		Quantity:  order.Quantity,
		Price:     order.Price,
		CreatedAt: order.CreatedAt.Unix(),
	}
	if order.FilledAt != nil {
		o.FilledAt = order.FilledAt.Unix()
	}
	return o
}

// positionToProto converts position model to proto
func positionToProto(position models.Position) *pb.Position {
	p := &pb.Position{
		Id:         position.Id.String(),
		EntryOrder: orderToProto(position.EntryOrder),
		Pnl:        position.PnL,
		PnlPct:     position.PnLPct,
		OpenedAt:   position.OpenedAt.Unix(),
	}
	if position.ExitOrder != nil {
		p.ExitOrder = orderToProto(*position.ExitOrder)
	}
	if position.ClosedAt != nil {
		p.ClosedAt = position.ClosedAt.Unix()
	}
	return p
}

// positionsToProto converts position models to proto
func positionsToProto(positions []models.Position) []*pb.Position {
	return lo.Map(positions, func(p models.Position, _ int) *pb.Position {
		return positionToProto(p)
	})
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

	metrics := backtest.Metrics()

	return &pb.Backtest{
		Id:                 backtest.Id.String(),
		Candlesticks:       candlesticks,
		BacktestParameters: backtestParametersToProto(backtest.Parameters),
		CreatedAt:          backtest.CreatedAt.Unix(),
		Metrics:            metricsToProto(metrics),
		Positions:          positionsToProto(backtest.Positions),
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

	s.cacheDelete(ctx, s.cacheKey("backtests"))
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

	key := s.cacheKey("backtest", req.Id)
	var resp pb.GetBacktestResponse
	if s.cacheGet(ctx, key, &resp) {
		return &resp, nil
	}

	backtest, err := s.handler.GetBacktest(ctx, id)
	if err != nil {
		return nil, err
	}

	resp = pb.GetBacktestResponse{Backtest: backtestToProto(backtest)}
	s.cacheSet(ctx, key, &resp, backtestCacheTTL)
	return &resp, nil
}

// DeleteBacktest deletes a backtest
func (s *Server) DeleteBacktest(ctx context.Context, req *pb.DeleteBacktestRequest) (*emptypb.Empty, error) {
	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, pkg.ErrBacktestInvalidId
	}
	if err := s.handler.DeleteBacktest(ctx, id); err != nil {
		return nil, err
	}
	s.cacheDelete(ctx, s.cacheKey("backtest", req.Id))
	s.cacheDelete(ctx, s.cacheKey("backtests"))
	return &emptypb.Empty{}, nil
}

// ListBacktests returns a list of backtests
func (s *Server) ListBacktests(ctx context.Context, req *emptypb.Empty) (*pb.ListBacktestsResponse, error) {
	key := s.cacheKey("backtests")
	var resp pb.ListBacktestsResponse
	if s.cacheGet(ctx, key, &resp) {
		return &resp, nil
	}

	backtests, err := s.handler.ListBacktests(ctx)
	if err != nil {
		return nil, err
	}

	resp = pb.ListBacktestsResponse{Backtests: backtestsToProto(backtests)}
	s.cacheSet(ctx, key, &resp, backtestCacheTTL)
	return &resp, nil
}
