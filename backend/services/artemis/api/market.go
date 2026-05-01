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

const marketCacheTTL = 1 * time.Hour

func marketModelToProto(market *models.Market) *pb.Market {
	if market == nil {
		return &pb.Market{}
	}
	return &pb.Market{
		Id:       market.Id,
		BrokerId: market.BrokerId,
		Symbol:   market.Symbol,
		Base:     market.Base,
		Enabled:  market.Enabled,
	}
}

func marketModelsToProto(markets []models.Market) []*pb.Market {
	if markets == nil {
		return []*pb.Market{}
	}
	return lo.Map(markets, func(m models.Market, _ int) *pb.Market {
		return marketModelToProto(&m)
	})
}

// ListMarkets returns the catalog of enabled markets.
func (s *Server) ListMarkets(ctx context.Context, req *emptypb.Empty) (*pb.ListMarketsResponse, error) {
	key := s.cacheKey("markets")
	var resp pb.ListMarketsResponse
	if s.cacheGet(ctx, key, &resp) {
		return &resp, nil
	}

	markets, err := s.handler.ListMarkets(ctx)
	if err != nil {
		s.logger.WithField("error", err).Error("market list failed")
		return nil, pkg.InternalError
	}
	resp = pb.ListMarketsResponse{Markets: marketModelsToProto(markets)}
	s.cacheSet(ctx, key, &resp, marketCacheTTL)
	return &resp, nil
}
