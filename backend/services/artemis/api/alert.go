package api

import (
	"context"
	"encoding/json"
	"time"

	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/google/uuid"
	"github.com/samber/lo"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/structpb"
)

const alertCacheTTL = 5 * time.Minute

// structToRawMessage marshals a proto Struct to json.RawMessage
func structToRawMessage(s *structpb.Struct) json.RawMessage {
	if s == nil {
		return json.RawMessage("{}")
	}
	b, err := s.MarshalJSON()
	if err != nil {
		return json.RawMessage("{}")
	}
	return b
}

// alertModelToProto converts alert model to proto
func alertModelToProto(alert *models.Alert) *pb.Alert {
	return &pb.Alert{
		Id:         alert.Id.String(),
		StrategyId: alert.StrategyId,
		BrokerId:   alert.BrokerId,
		SymbolId:   alert.SymbolId,
		IntervalId: alert.IntervalId,
		Parameters: string(alert.Parameters),
		Active:     alert.Active,
	}
}

// alertModelsToProto converts list of alert models to proto
func alertModelsToProto(alerts []models.Alert) []*pb.Alert {
	if alerts == nil {
		return []*pb.Alert{}
	}
	return lo.Map(alerts, func(alert models.Alert, _ int) *pb.Alert {
		return alertModelToProto(&alert)
	})
}

// createAlertRequestToModel converts a CreateAlertRequest to an Alert model
func createAlertRequestToModel(req *pb.CreateAlertRequest) models.Alert {
	return models.Alert{
		StrategyId: req.StrategyId,
		BrokerId:   req.BrokerId,
		SymbolId:   req.SymbolId,
		IntervalId: req.IntervalId,
		Parameters: structToRawMessage(req.Parameters),
		Active:     true,
	}
}

// updateAlertRequestToModel converts an UpdateAlertRequest Alert proto to an Alert model
func updateAlertRequestToModel(id uuid.UUID, req *pb.UpdateAlertRequest) models.Alert {
	return models.Alert{
		Id:         id,
		StrategyId: req.Alert.StrategyId,
		BrokerId:   req.Alert.BrokerId,
		SymbolId:   req.Alert.SymbolId,
		IntervalId: req.Alert.IntervalId,
		Parameters: json.RawMessage(req.Alert.Parameters),
		Active:     req.Alert.Active,
	}
}

// CreateAlert creates a new alert
func (s *Server) CreateAlert(ctx context.Context, req *pb.CreateAlertRequest) (*pb.CreateAlertResponse, error) {
	alert, err := s.handler.CreateAlert(ctx, createAlertRequestToModel(req))
	if err != nil {
		s.logger.Errorf("alert create failed: %s", err)
		return nil, pkg.InternalError
	}
	s.cacheDelete(ctx, s.cacheKey("alerts"))
	return &pb.CreateAlertResponse{Alert: alertModelToProto(alert)}, nil
}

// ListAlerts returns all alerts
func (s *Server) ListAlerts(ctx context.Context, req *pb.ListAlertsRequest) (*pb.ListAlertsResponse, error) {
	key := s.cacheKey("alerts")
	var resp pb.ListAlertsResponse
	if s.cacheGet(ctx, key, &resp) {
		return &resp, nil
	}

	var active *bool
	if req.Active != nil {
		v := req.Active.Value
		active = &v
	}

	alerts, err := s.handler.ListAlerts(ctx, active)
	if err != nil {
		s.logger.Errorf("alert list failed: %s", err)
		return nil, pkg.InternalError
	}

	resp = pb.ListAlertsResponse{Alerts: alertModelsToProto(alerts)}
	s.cacheSet(ctx, key, &resp, alertCacheTTL)
	return &resp, nil
}

// GetAlert returns an alert by id
func (s *Server) GetAlert(ctx context.Context, req *pb.GetAlertRequest) (*pb.GetAlertResponse, error) {
	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, pkg.ErrAlertInvalidId
	}

	key := s.cacheKey("alert", req.Id)
	var resp pb.GetAlertResponse
	if s.cacheGet(ctx, key, &resp) {
		return &resp, nil
	}

	alert, err := s.handler.GetAlert(ctx, id)
	if err != nil {
		s.logger.Errorf("alert get failed: %s", err)
		return nil, pkg.InternalError
	}

	resp = pb.GetAlertResponse{Alert: alertModelToProto(alert)}
	s.cacheSet(ctx, key, &resp, alertCacheTTL)
	return &resp, nil
}

// UpdateAlert updates an existing alert
func (s *Server) UpdateAlert(ctx context.Context, req *pb.UpdateAlertRequest) (*pb.UpdateAlertResponse, error) {
	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, pkg.ErrAlertInvalidId
	}

	alert, err := s.handler.UpdateAlert(ctx, updateAlertRequestToModel(id, req))
	if err != nil {
		s.logger.Errorf("alert update failed: %s", err)
		return nil, pkg.InternalError
	}
	s.cacheDelete(ctx, s.cacheKey("alert", req.Id))
	s.cacheDelete(ctx, s.cacheKey("alerts"))
	return &pb.UpdateAlertResponse{Alert: alertModelToProto(alert)}, nil
}

// DeleteAlert deletes an alert by id
func (s *Server) DeleteAlert(ctx context.Context, req *pb.DeleteAlertRequest) (*emptypb.Empty, error) {
	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, pkg.ErrAlertInvalidId
	}

	if err := s.handler.DeleteAlert(ctx, id); err != nil {
		s.logger.Errorf("alert delete failed: %s", err)
		return nil, pkg.InternalError
	}
	s.cacheDelete(ctx, s.cacheKey("alert", req.Id))
	s.cacheDelete(ctx, s.cacheKey("alerts"))
	return &emptypb.Empty{}, nil
}
