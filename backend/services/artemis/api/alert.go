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

// alertToProto converts alert model to proto
func alertToProto(alert *models.Alert) *pb.Alert {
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

// alertsToProto converts list of alert models to proto
func alertsToProto(alerts []models.Alert) []*pb.Alert {
	if alerts == nil {
		return []*pb.Alert{}
	}
	return lo.Map(alerts, func(alert models.Alert, _ int) *pb.Alert {
		return alertToProto(&alert)
	})
}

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

// CreateAlert creates a new alert
func (s *Server) CreateAlert(ctx context.Context, req *pb.CreateAlertRequest) (*pb.CreateAlertResponse, error) {
	alert, err := s.handler.CreateAlert(ctx, models.Alert{
		StrategyId: req.StrategyId,
		BrokerId:   req.BrokerId,
		SymbolId:   req.SymbolId,
		IntervalId: req.IntervalId,
		Parameters: structToRawMessage(req.Parameters),
		Active:     true,
	})
	if err != nil {
		return nil, err
	}
	s.cacheDelete(ctx, s.cacheKey("alerts"))
	return &pb.CreateAlertResponse{Alert: alertToProto(alert)}, nil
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
		return nil, err
	}

	resp = pb.ListAlertsResponse{Alerts: alertsToProto(alerts)}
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
		return nil, err
	}

	resp = pb.GetAlertResponse{Alert: alertToProto(alert)}
	s.cacheSet(ctx, key, &resp, alertCacheTTL)
	return &resp, nil
}

// UpdateAlert updates an existing alert
func (s *Server) UpdateAlert(ctx context.Context, req *pb.UpdateAlertRequest) (*pb.UpdateAlertResponse, error) {
	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, pkg.ErrAlertInvalidId
	}

	existing, err := s.handler.GetAlert(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.StrategyId != "" {
		existing.StrategyId = req.StrategyId
	}
	if req.BrokerId != 0 {
		existing.BrokerId = req.BrokerId
	}
	if req.SymbolId != 0 {
		existing.SymbolId = req.SymbolId
	}
	if req.IntervalId != "" {
		existing.IntervalId = req.IntervalId
	}
	if req.Parameters != nil {
		existing.Parameters = structToRawMessage(req.Parameters)
	}
	existing.Active = req.Active

	alert, err := s.handler.UpdateAlert(ctx, *existing)
	if err != nil {
		return nil, err
	}
	s.cacheDelete(ctx, s.cacheKey("alert", req.Id))
	s.cacheDelete(ctx, s.cacheKey("alerts"))
	return &pb.UpdateAlertResponse{Alert: alertToProto(alert)}, nil
}

// DeleteAlert deletes an alert by id
func (s *Server) DeleteAlert(ctx context.Context, req *pb.DeleteAlertRequest) (*emptypb.Empty, error) {
	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, pkg.ErrAlertInvalidId
	}
	if err := s.handler.DeleteAlert(ctx, id); err != nil {
		return nil, err
	}
	s.cacheDelete(ctx, s.cacheKey("alert", req.Id))
	s.cacheDelete(ctx, s.cacheKey("alerts"))
	return &emptypb.Empty{}, nil
}
