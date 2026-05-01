package alerting

import (
	"context"
	"encoding/json"

	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	artemisModels "github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/sirupsen/logrus"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/structpb"
)

type Alerting struct {
	artemis pb.ArtemisServiceClient
	logger  *logrus.Entry
}

func New(artemis pb.ArtemisServiceClient) *Alerting {
	return &Alerting{
		artemis: artemis,
		logger:  logrus.WithField("module", "alerting"),
	}
}

// OnCandle is called for every candle published to the stream. It checks
// which alert timeframes are triggered by this candle and evaluates the
// matching active alerts.
func (a *Alerting) OnCandle(ctx context.Context, cs artemisModels.CandleStick) {
	ts := cs.Timestamp.Unix()

	// Get all timeframes
	timeframesResp, err := a.artemis.ListTimeframes(ctx, &emptypb.Empty{})
	if err != nil {
		a.logger.WithError(err).Error("failed to list timeframes")
		return
	}
	a.logger.Debugf("listed %d timeframes", len(timeframesResp.Timeframes))

	// Get all active alerts
	activeTrue := true
	alertsResp, err := a.artemis.ListAlerts(ctx, &pb.ListAlertsRequest{Active: &activeTrue})
	if err != nil {
		a.logger.WithError(err).Error("failed to list alerts")
		return
	}
	a.logger.Debugf("listed %d alerts", len(alertsResp.Alerts))

	for _, tf := range timeframesResp.Timeframes {
		// Skip timeframes with no duration or not triggered by this candle
		if tf.Seconds == 0 || ts%tf.Seconds != 0 {
			continue
		}
		// Evaluate against all matching alerts
		for _, alert := range alertsResp.Alerts {
			if alert.BrokerId != cs.BrokerId || alert.MarketId != cs.MarketId || alert.TimeframeId != tf.Id {
				continue
			}
			a.logger.Debugf("evaluating alert %s for timeframe %s", alert.Id, tf.Acronym)
			go a.evaluate(ctx, alert, tf.Id, ts)
		}
	}
}

// evaluate fetches the candle window, runs the strategy, and fires only the
// signal whose timestamp matches the current timeframe boundary.
func (a *Alerting) evaluate(ctx context.Context, alert *pb.Alert, timeframeId int32, timestamp int64) {
	candlesResp, err := a.artemis.ListCandlesticks(ctx, &pb.ListCandlesticksRequest{
		CandlestickSelector: &pb.CandlestickSelector{
			TimeframeId: timeframeId,
		},
	})
	if err != nil {
		a.logger.WithError(err).Errorf("failed to fetch candles for alert %s", alert.Id)
		return
	}

	params, err := jsonToStruct(alert.Parameters)
	if err != nil {
		a.logger.WithError(err).Errorf("failed to parse parameters for alert %s", alert.Id)
		return
	}

	signals, err := a.artemis.RunStrategy(ctx, &pb.RunStrategyRequest{
		Id:           alert.StrategyId,
		Parameters:   params,
		Candlesticks: candlesResp.Candlesticks,
	})
	if err != nil {
		a.logger.WithError(err).Errorf("strategy run failed for alert %s", alert.Id)
		return
	}

	if len(signals.Signals) == 0 {
		return
	}
	sig := signals.Signals[len(signals.Signals)-1]
	if sig.Timestamp != timestamp {
		return
	}
	a.logger.WithFields(logrus.Fields{
		"alert_id":     alert.Id,
		"strategy_id":  alert.StrategyId,
		"broker_id":    alert.BrokerId,
		"market_id":    alert.MarketId,
		"timeframe_id": timeframeId,
		"signal_side":  sig.Side,
		"signal_time":  sig.Timestamp,
	}).Info("signal fired")
}

// jsonToStruct converts a JSON string to a protobuf Struct.
func jsonToStruct(raw string) (*structpb.Struct, error) {
	if raw == "" || raw == "{}" {
		return &structpb.Struct{}, nil
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return nil, err
	}
	return structpb.NewStruct(m)
}
