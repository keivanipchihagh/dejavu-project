package api

import (
	"context"
	"time"

	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/samber/lo"
	"google.golang.org/protobuf/types/known/emptypb"
)

const symbolCacheTTL = 1 * time.Hour

// symbolToProto converts symbol model to proto
func symbolToProto(symbol *models.Symbol) *pb.Symbol {
	if symbol == nil {
		return &pb.Symbol{}
	}
	return &pb.Symbol{
		Id:   symbol.Id,
		Name: symbol.Name,
	}
}

// symbolsToProto converts list of symbol models to proto
func symbolsToProto(symbols []models.Symbol) []*pb.Symbol {
	if symbols == nil {
		return []*pb.Symbol{}
	}
	return lo.Map(symbols, func(symbol models.Symbol, _ int) *pb.Symbol {
		return symbolToProto(&symbol)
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
		return nil, err
	}

	resp = pb.ListSymbolsResponse{Symbols: symbolsToProto(symbols)}
	s.cacheSet(ctx, key, &resp, symbolCacheTTL)
	return &resp, nil
}
