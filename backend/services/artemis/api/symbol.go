package api

import (
	"context"

	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/samber/lo"
	"google.golang.org/protobuf/types/known/emptypb"
)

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
	symbols, err := s.handler.ListSymbols(ctx)
	if err != nil {
		return nil, err
	}
	return &pb.ListSymbolsResponse{
		Symbols: symbolsToProto(symbols),
	}, nil
}
