package api

import (
	"context"

	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/samber/lo"
	"google.golang.org/protobuf/types/known/emptypb"
)

// brokerToProto convert broker model to proto
func brokerToProto(broker *models.Broker) *pb.Broker {
	if broker == nil {
		return &pb.Broker{}
	}
	return &pb.Broker{
		Id:   broker.Id,
		Name: broker.Name,
	}
}

// brokersToProto converts broker models to proto
func brokersToProto(brokers []models.Broker) []*pb.Broker {
	if brokers == nil {
		return []*pb.Broker{}
	}
	return lo.Map(brokers, func(broker models.Broker, _ int) *pb.Broker {
		return brokerToProto(&broker)
	})
}

// ListBrokers returns a list of brokers
func (s *Server) ListBrokers(ctx context.Context, req *emptypb.Empty) (*pb.ListBrokersResponse, error) {
	brokers, err := s.handler.ListBrokers(ctx)
	if err != nil {
		return nil, err
	}
	return &pb.ListBrokersResponse{
		Brokers: brokersToProto(brokers),
	}, nil
}
