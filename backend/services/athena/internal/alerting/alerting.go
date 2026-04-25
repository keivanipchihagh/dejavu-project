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

const candleWindow = 200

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

// OnCandle is called for every 1m candle ingested. It checks which alert
// intervals are closed by this candle and evaluates matching active alerts.
func (a *Alerting) OnCandle(ctx context.Context, cs artemisModels.CandleStick) {
	ts := cs.Timestamp.Unix()

	intervalsResp, err := a.artemis.ListIntervals(ctx, &emptypb.Empty{})
	if err != nil {
		a.logger.WithError(err).Error("failed to list intervals")
		return
	}

	for _, interval := range intervalsResp.Intervals {
		if interval.Seconds == 0 || ts%interval.Seconds != 0 {
			continue
		}

		alertsResp, err := a.artemis.ListAlerts(ctx, &emptypb.Empty{})
		if err != nil {
			a.logger.WithError(err).Error("failed to list alerts")
			return
		}

		for _, alert := range alertsResp.Alerts {
			if !alert.Active {
				continue
			}
			if alert.Broker != cs.Broker || alert.Symbol != cs.Symbol || alert.Interval != interval.Id {
				continue
			}
			go a.evaluate(ctx, alert, interval.Id, ts, interval.Seconds)
		}
	}
}

// evaluate fetches the candle window, runs the strategy, and fires only the
// signal whose timestamp matches the current interval boundary.
func (a *Alerting) evaluate(ctx context.Context, alert *pb.Alert, intervalId string, boundaryTs, secs int64) {
	from := boundaryTs - int64(candleWindow)*secs

	candlesResp, err := a.artemis.ListCandlesticks(ctx, &pb.ListCandlesticksRequest{
		CandlestickSelector: &pb.CandlestickSelector{
			IntervalId: intervalId,
			From:       from,
			To:         boundaryTs,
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
	if sig.Timestamp != boundaryTs {
		return
	}
	a.logger.WithFields(logrus.Fields{
		"alert_id":    alert.Id,
		"strategy_id": alert.StrategyId,
		"broker":      alert.Broker,
		"symbol":      alert.Symbol,
		"interval":    intervalId,
		"signal_side": sig.Side,
		"signal_time": sig.Timestamp,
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
