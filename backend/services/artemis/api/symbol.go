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

const symbolCacheTTL = 1 * time.Hour

// symbolModelToProto converts symbol model to proto
func symbolModelToProto(symbol *models.Symbol) *pb.Symbol {
	if symbol == nil {
		return &pb.Symbol{}
	}
	return &pb.Symbol{
		Id:   symbol.Id,
		Name: symbol.Name,
	}
}

// symbolModelsToProto converts list of symbol models to proto
func symbolModelsToProto(symbols []models.Symbol) []*pb.Symbol {
	if symbols == nil {
		return []*pb.Symbol{}
	}
	return lo.Map(symbols, func(symbol models.Symbol, _ int) *pb.Symbol {
		return symbolModelToProto(&symbol)
	})
}

// ListSymbols returns a list of symbols
func (s *Server) ListSymbols(ctx context.Context, req *emptypb.Empty) (*pb.ListSymbolsResponse, error) {
	key := s.cacheKey("symbols")
	var resp pb.ListSymbolsResponse
	if s.cacheGet(ctx, key, &resp) {
		return &resp, nil
	}

	symbols, err := s.handler.ListSymbols(ctx)
	if err != nil {
		s.logger.Errorf("symbol list failed: %s", err)
		return nil, pkg.InternalError
	}
	resp = pb.ListSymbolsResponse{Symbols: symbolModelsToProto(symbols)}
	s.cacheSet(ctx, key, &resp, symbolCacheTTL)
	return &resp, nil
}
