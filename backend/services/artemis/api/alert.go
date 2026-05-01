package api

import (
	"context"
	"encoding/json"
	"time"

	"github.com/dejavu-project/pkg/jwt"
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
		MarketId:   alert.MarketId,
		TimeframeId: alert.TimeframeId,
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
		MarketId:   req.MarketId,
		TimeframeId: req.TimeframeId,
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
		MarketId:   req.Alert.MarketId,
		TimeframeId: req.Alert.TimeframeId,
		Parameters: json.RawMessage(req.Alert.Parameters),
		Active:     req.Alert.Active,
	}
}

// CreateAlert creates a new alert under the authenticated user.
func (s *Server) CreateAlert(ctx context.Context, req *pb.CreateAlertRequest) (*pb.CreateAlertResponse, error) {
	userId, _ := jwt.GetUserIdFromContext(ctx)
	alert, err := s.handler.CreateAlert(ctx, userId, createAlertRequestToModel(req))
	if err != nil {
		s.logger.WithField("error", err).Error("alert create failed")
		return nil, pkg.InternalError
	}
	s.cacheDelete(ctx, s.userCacheKey(userId, "alerts"))
	return &pb.CreateAlertResponse{Alert: alertModelToProto(alert)}, nil
}

// ListAlerts returns the authenticated user's alerts.
func (s *Server) ListAlerts(ctx context.Context, req *pb.ListAlertsRequest) (*pb.ListAlertsResponse, error) {
	userId, _ := jwt.GetUserIdFromContext(ctx)
	key := s.userCacheKey(userId, "alerts")
	var resp pb.ListAlertsResponse
	if s.cacheGet(ctx, key, &resp) {
		return &resp, nil
	}

	alerts, err := s.handler.ListAlerts(ctx, userId, req.Active)
	if err != nil {
		s.logger.WithField("error", err).Error("alert list failed")
		return nil, pkg.InternalError
	}

	resp = pb.ListAlertsResponse{Alerts: alertModelsToProto(alerts)}
	s.cacheSet(ctx, key, &resp, alertCacheTTL)
	return &resp, nil
}

// GetAlert returns an alert by id, scoped to the authenticated user.
func (s *Server) GetAlert(ctx context.Context, req *pb.GetAlertRequest) (*pb.GetAlertResponse, error) {
	userId, _ := jwt.GetUserIdFromContext(ctx)
	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, pkg.ErrAlertInvalidId
	}

	key := s.userCacheKey(userId, "alert", req.Id)
	var resp pb.GetAlertResponse
	if s.cacheGet(ctx, key, &resp) {
		return &resp, nil
	}

	alert, err := s.handler.GetAlert(ctx, id, userId)
	if err != nil {
		s.logger.WithField("error", err).Error("alert get failed")
		return nil, pkg.InternalError
	}

	resp = pb.GetAlertResponse{Alert: alertModelToProto(alert)}
	s.cacheSet(ctx, key, &resp, alertCacheTTL)
	return &resp, nil
}

// UpdateAlert updates an existing alert owned by the authenticated user.
func (s *Server) UpdateAlert(ctx context.Context, req *pb.UpdateAlertRequest) (*pb.UpdateAlertResponse, error) {
	userId, _ := jwt.GetUserIdFromContext(ctx)
	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, pkg.ErrAlertInvalidId
	}

	alert, err := s.handler.UpdateAlert(ctx, userId, updateAlertRequestToModel(id, req))
	if err != nil {
		s.logger.WithField("error", err).Error("alert update failed")
		return nil, pkg.InternalError
	}
	s.cacheDelete(ctx, s.userCacheKey(userId, "alert", req.Id))
	s.cacheDelete(ctx, s.userCacheKey(userId, "alerts"))
	return &pb.UpdateAlertResponse{Alert: alertModelToProto(alert)}, nil
}

// DeleteAlert deletes an alert by id, scoped to the authenticated user.
func (s *Server) DeleteAlert(ctx context.Context, req *pb.DeleteAlertRequest) (*emptypb.Empty, error) {
	userId, _ := jwt.GetUserIdFromContext(ctx)
	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, pkg.ErrAlertInvalidId
	}

	if err := s.handler.DeleteAlert(ctx, id, userId); err != nil {
		s.logger.WithField("error", err).Error("alert delete failed")
		return nil, pkg.InternalError
	}
	s.cacheDelete(ctx, s.userCacheKey(userId, "alert", req.Id))
	s.cacheDelete(ctx, s.userCacheKey(userId, "alerts"))
	return &emptypb.Empty{}, nil
}
