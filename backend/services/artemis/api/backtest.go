package api

import (
	"context"
	"time"

	"github.com/dejavu-project/pkg/jwt"
	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/google/uuid"
	"github.com/samber/lo"
	"google.golang.org/protobuf/types/known/emptypb"
)

const backtestCacheTTL = 60 * time.Second

// backtestParametersProtoToModel converts backtest parameters proto to model
func backtestParametersProtoToModel(backtestParameters *pb.BacktestParameters) models.BacktestParameters {
	return models.BacktestParameters{
		Capital:           backtestParameters.Capital,
		CommissionPtc:     backtestParameters.CommissionPtc,
		Slippage:          backtestParameters.Slippage,
		RiskPerTrade:      backtestParameters.RiskPerTrade,
		BrokerId:          backtestParameters.BrokerId,
		MarketId:          backtestParameters.MarketId,
		TimeframeId:       backtestParameters.TimeframeId,
		AllowShorts:       backtestParameters.AllowShorts,
		ReverseOnOpposite: backtestParameters.ReverseOnOpposite,
	}
}

// backtestParametersModelToProto converts backtest parameters model to proto
func backtestParametersModelToProto(backtestParameters models.BacktestParameters) *pb.BacktestParameters {
	return &pb.BacktestParameters{
		Capital:           backtestParameters.Capital,
		CommissionPtc:     backtestParameters.CommissionPtc,
		Slippage:          backtestParameters.Slippage,
		RiskPerTrade:      backtestParameters.RiskPerTrade,
		Strategy:          strategyModelToProto(&backtestParameters.Strategy),
		BrokerId:          backtestParameters.BrokerId,
		MarketId:          backtestParameters.MarketId,
		TimeframeId:       backtestParameters.TimeframeId,
		AllowShorts:       backtestParameters.AllowShorts,
		ReverseOnOpposite: backtestParameters.ReverseOnOpposite,
	}
}

// metricsModelToProto converts backtest metrics model to proto
func metricsModelToProto(m models.BacktestMetrics) *pb.BacktestMetrics {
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

// orderModelToProto converts order model to proto. Model and proto
// enums share the same numeric layout (0 = unspecified, 1+ = real
// values) so all three casts are identity.
func orderModelToProto(order models.Order) *pb.Order {
	o := &pb.Order{
		Id:        order.Id.String(),
		Side:      pb.OrderSide(order.Side),
		Type:      pb.OrderType(order.Type),
		Status:    pb.OrderStatus(order.Status),
		Quantity:  order.Quantity,
		Price:     order.Price,
		CreatedAt: order.CreatedAt.Unix(),
	}
	if order.FilledAt != nil {
		o.FilledAt = order.FilledAt.Unix()
	}
	return o
}

// positionModelToProto converts position model to proto
func positionModelToProto(position models.Position) *pb.Position {
	p := &pb.Position{
		Id:         position.Id.String(),
		Side:       pb.OrderSide(position.Side),
		EntryOrder: orderModelToProto(position.EntryOrder),
		Pnl:        position.PnL,
		PnlPct:     position.PnLPct,
		OpenedAt:   position.OpenedAt.Unix(),
	}
	if position.ExitOrder != nil {
		p.ExitOrder = orderModelToProto(*position.ExitOrder)
	}
	if position.ClosedAt != nil {
		p.ClosedAt = position.ClosedAt.Unix()
	}
	return p
}

// positionModelsToProto converts position models to proto
func positionModelsToProto(positions []models.Position) []*pb.Position {
	return lo.Map(positions, func(p models.Position, _ int) *pb.Position {
		return positionModelToProto(p)
	})
}

// backtestModelToProto converts backtest model to proto
func backtestModelToProto(backtest *models.Backtest) *pb.Backtest {
	if backtest == nil {
		return &pb.Backtest{}
	}

	var candlesticks []*pb.Candlestick
	for _, candlestick := range backtest.Candlesticks {
		candlesticks = append(candlesticks, candlestickModelToProto(candlestick))
	}

	metrics := backtest.Metrics()

	return &pb.Backtest{
		Id:                 backtest.Id.String(),
		Signals:            signalModelsToProto(backtest.Signals),
		Candlesticks:       candlesticks,
		BacktestParameters: backtestParametersModelToProto(backtest.Parameters),
		CreatedAt:          backtest.CreatedAt.Unix(),
		Metrics:            metricsModelToProto(metrics),
		Positions:          positionModelsToProto(backtest.Positions),
	}
}

// backtestModelsToProto converts backtest models to proto
func backtestModelsToProto(backtests []models.Backtest) []*pb.Backtest {
	if backtests == nil {
		return []*pb.Backtest{}
	}
	return lo.Map(backtests, func(backtest models.Backtest, _ int) *pb.Backtest {
		return backtestModelToProto(&backtest)
	})
}

// RunBacktest runs a backtest under the authenticated user.
func (s *Server) RunBacktest(ctx context.Context, req *pb.RunBacktestRequest) (*pb.RunBacktestResponse, error) {
	userId, _ := jwt.GetUserIdFromContext(ctx)
	candlesticks := candlestickProtosToModels(req.Candlesticks)
	backtestParameters := backtestParametersProtoToModel(req.BacktestParameters)
	backtest, err := s.handler.RunBacktest(ctx, userId, req.StrategyId, req.Parameters, backtestParameters, candlesticks)
	if err != nil {
		s.logger.WithField("error", err).Error("backtest run failed")
		return nil, pkg.InternalError
	}

	s.cacheDelete(ctx, s.userCacheKey(userId, "backtests"))
	return &pb.RunBacktestResponse{
		Backtest: backtestModelToProto(backtest),
	}, nil
}

// GetBacktest returns a backtest belonging to the authenticated user.
func (s *Server) GetBacktest(ctx context.Context, req *pb.GetBacktestRequest) (*pb.GetBacktestResponse, error) {
	userId, _ := jwt.GetUserIdFromContext(ctx)
	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, pkg.ErrBacktestInvalidId
	}

	key := s.userCacheKey(userId, "backtest", req.Id)
	var resp pb.GetBacktestResponse
	if s.cacheGet(ctx, key, &resp) {
		return &resp, nil
	}

	backtest, err := s.handler.GetBacktest(ctx, id, userId)
	if err != nil {
		s.logger.WithField("error", err).Error("backtest get failed")
		return nil, pkg.InternalError
	}

	resp = pb.GetBacktestResponse{Backtest: backtestModelToProto(backtest)}
	s.cacheSet(ctx, key, &resp, backtestCacheTTL)
	return &resp, nil
}

// DeleteBacktest deletes a backtest belonging to the authenticated user.
func (s *Server) DeleteBacktest(ctx context.Context, req *pb.DeleteBacktestRequest) (*emptypb.Empty, error) {
	userId, _ := jwt.GetUserIdFromContext(ctx)
	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, pkg.ErrBacktestInvalidId
	}
	if err := s.handler.DeleteBacktest(ctx, id, userId); err != nil {
		s.logger.WithField("error", err).Error("backtest delete failed")
		return nil, pkg.InternalError
	}
	s.cacheDelete(ctx, s.userCacheKey(userId, "backtest", req.Id))
	s.cacheDelete(ctx, s.userCacheKey(userId, "backtests"))
	return &emptypb.Empty{}, nil
}

// ListBacktests returns the authenticated user's backtests.
func (s *Server) ListBacktests(ctx context.Context, req *emptypb.Empty) (*pb.ListBacktestsResponse, error) {
	userId, _ := jwt.GetUserIdFromContext(ctx)
	key := s.userCacheKey(userId, "backtests")
	var resp pb.ListBacktestsResponse
	if s.cacheGet(ctx, key, &resp) {
		return &resp, nil
	}

	backtests, err := s.handler.ListBacktests(ctx, userId)
	if err != nil {
		s.logger.WithField("error", err).Error("backtest list failed")
		return nil, pkg.InternalError
	}

	resp = pb.ListBacktestsResponse{Backtests: backtestModelsToProto(backtests)}
	s.cacheSet(ctx, key, &resp, backtestCacheTTL)
	return &resp, nil
}
