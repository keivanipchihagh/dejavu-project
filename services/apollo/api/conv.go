package api

import (
	pb "github.com/dejavu-project/services/apollo/api/proto/src/go"
	"github.com/dejavu-project/services/apollo/pkg/models"
)

// brokerToProto converts a broker to a proto broker
func brokerToProto(broker *models.Broker) *pb.Broker {
	if broker == nil {
		return &pb.Broker{}
	}
	return &pb.Broker{
		Id:   broker.Id,
		Name: broker.Name,
	}
}

// symbolToProto converts a symbol to a proto symbol
func symbolToProto(symbol *models.Symbol) *pb.Symbol {
	if symbol == nil {
		return &pb.Symbol{}
	}
	return &pb.Symbol{
		Id:   symbol.Id,
		Name: symbol.Name,
	}
}

// intervalToProto converts an interval to a proto interval
func intervalToProto(interval *models.Interval) *pb.Interval {
	if interval == nil {
		return &pb.Interval{}
	}
	return &pb.Interval{
		Id:   interval.Id,
		Name: interval.Name,
	}
}
