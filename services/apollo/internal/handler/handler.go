package handler

import (
	"context"
	"net/http"
	"strings"
	"text/template"

	"github.com/dejavu-project/services/apollo/pkg/models"
	"github.com/dejavu-project/services/apollo/pkg/repositories"
	artemisModels "github.com/dejavu-project/services/artemis/pkg/models"
	artemisRepositories "github.com/dejavu-project/services/artemis/pkg/repositories"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/sirupsen/logrus"
)

type Handler struct {
	templates    *template.Template
	Mux          *http.ServeMux
	userRepo     repositories.UserRepository
	backtestRepo artemisRepositories.BacktestRepository
	symbolRepo   repositories.SymbolRepository
	brokerRepo   repositories.BrokerRepository
	intervalRepo repositories.IntervalRepository
	ctx          context.Context
}

func NewHandler(
	userRepo repositories.UserRepository,
	backtestRepo artemisRepositories.BacktestRepository,
	symbolRepo repositories.SymbolRepository,
	brokerRepo repositories.BrokerRepository,
	intervalRepo repositories.IntervalRepository,
) *Handler {

	// Create template with custom functions
	tmpl := template.New("").Funcs(template.FuncMap{
		"formatCurrency": func(d decimal.Decimal) string {
			return "$" + d.Round(3).String()
		},
		"formatPercentage": func(d decimal.Decimal) string {
			return d.Round(3).String() + "%"
		},
		"hasValue": func(v interface{}) bool {
			return v != nil
		},
	})

	templates, err := tmpl.ParseGlob("services/apollo/internal/templates/*.html")
	if err != nil {
		logrus.WithError(err).Error("failed to parse templates")
	}

	h := &Handler{
		templates:    templates,
		userRepo:     userRepo,
		backtestRepo: backtestRepo,
		symbolRepo:   symbolRepo,
		brokerRepo:   brokerRepo,
		intervalRepo: intervalRepo,
		ctx:          context.Background(),
	}

	h.Mux = http.NewServeMux()

	// Route handlers
	h.Mux.HandleFunc("/", h.withMiddleware(h.OverviewHandler))
	h.Mux.HandleFunc("/chart", h.withMiddleware(h.ChartHandler))
	h.Mux.HandleFunc("/backtests", h.withMiddleware(h.BacktestsHandler))
	h.Mux.HandleFunc("/backtests/", h.withMiddleware(h.BacktestHandler))
	h.Mux.HandleFunc("/indicators", h.withMiddleware(h.IndicatorsHandler))

	// Static files
	fs := http.FileServer(http.Dir("services/apollo/internal/static"))
	h.Mux.Handle("/static/", http.StripPrefix("/static/", fs))

	return h
}

// OverviewHandler renders the `overview.html` template
func (h *Handler) OverviewHandler(w http.ResponseWriter, r *http.Request) {
	user := h.getUserFromContext(r).(*models.User)

	data := map[string]interface{}{
		"User": user,
	}

	err := h.templates.ExecuteTemplate(w, "overview.html", data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		logrus.WithError(err).Error("failed to execute template")
	}
}

// ChartHandler renders the `chart.html` template
func (h *Handler) ChartHandler(w http.ResponseWriter, r *http.Request) {
	user := h.getUserFromContext(r).(*models.User)

	data := map[string]interface{}{
		"User": user,
	}

	err := h.templates.ExecuteTemplate(w, "chart.html", data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		logrus.WithError(err).Error("failed to execute template")
	}
}

// BacktestsHandler renders the `backtests.html` template
func (h *Handler) BacktestsHandler(w http.ResponseWriter, r *http.Request) {
	user := h.getUserFromContext(r).(*models.User)

	// Get backtests
	backtests, err := h.backtestRepo.List(h.ctx)
	if err != nil {
		logrus.WithError(err).Error("failed to get backtests")
		backtests = []artemisModels.Backtest{}
	}

	data := map[string]interface{}{
		"User":      user,
		"Backtests": backtests,
	}

	err = h.templates.ExecuteTemplate(w, "backtests.html", data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		logrus.WithError(err).Error("failed to execute template")
	}
}

func (h *Handler) BacktestHandler(w http.ResponseWriter, r *http.Request) {
	// Extract the ID from the URL path
	path := strings.TrimPrefix(r.URL.Path, "/backtests/")
	if path == "" {
		http.Error(w, "Backtest ID is required", http.StatusBadRequest)
		return
	}

	// Parse the ID
	backtestId, err := uuid.Parse(path)
	if err != nil {
		http.Error(w, "Invalid backtest ID", http.StatusBadRequest)
		logrus.WithError(err).Error("failed to parse backtest ID")
		return
	}

	user := h.getUserFromContext(r).(*models.User)

	// Get the specific backtest
	backtest, err := h.backtestRepo.Get(h.ctx, backtestId)
	if err != nil {
		http.Error(w, "Backtest not found", http.StatusNotFound)
		logrus.WithError(err).WithField("backtestId", backtestId).Error("failed to get backtest")
		return
	}

	data := map[string]interface{}{
		"User":     user,
		"Backtest": backtest,
	}

	err = h.templates.ExecuteTemplate(w, "backtest.html", data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		logrus.WithError(err).Error("failed to execute template")
	}
}

// IndicatorsHandler renders the `indicators.html` template
func (h *Handler) IndicatorsHandler(w http.ResponseWriter, r *http.Request) {
	user := h.getUserFromContext(r).(*models.User)

	// Get indicators from the registry
	indicators := []artemisModels.Indicator{
		{Id: "rsi", Name: "Relative Strength Index", Acronym: "RSI", Description: "Momentum oscillator that measures the speed and magnitude of price changes", Category: "Momentum", Tags: []string{"momentum", "oscillator", "overbought", "oversold"}},
		{Id: "macd", Name: "Moving Average Convergence Divergence", Acronym: "MACD", Description: "Trend-following momentum indicator that shows the relationship between two moving averages", Category: "Trend", Tags: []string{"trend", "momentum", "moving-average"}},
		{Id: "ema", Name: "Exponential Moving Average", Acronym: "EMA", Description: "Type of moving average that gives more weight to recent prices", Category: "Trend", Tags: []string{"trend", "moving-average", "smoothing"}},
		{Id: "boll", Name: "Bollinger Bands", Acronym: "BB", Description: "Volatility indicator consisting of a middle band and two outer bands", Category: "Volatility", Tags: []string{"volatility", "bands", "support", "resistance"}},
		{Id: "atr", Name: "Average True Range", Acronym: "ATR", Description: "Volatility indicator that measures market volatility", Category: "Volatility", Tags: []string{"volatility", "range", "risk"}},
		{Id: "cci", Name: "Commodity Channel Index", Acronym: "CCI", Description: "Momentum oscillator used to identify cyclical trends", Category: "Momentum", Tags: []string{"momentum", "oscillator", "cyclical"}},
		{Id: "ichimoku", Name: "Ichimoku Cloud", Acronym: "ICH", Description: "Comprehensive indicator that provides support/resistance, trend direction, and momentum", Category: "Trend", Tags: []string{"trend", "support", "resistance", "cloud"}},
		{Id: "kama", Name: "Kaufman's Adaptive Moving Average", Acronym: "KAMA", Description: "Adaptive moving average that adjusts to market volatility", Category: "Trend", Tags: []string{"trend", "adaptive", "moving-average"}},
		{Id: "hma", Name: "Hull Moving Average", Acronym: "HMA", Description: "Weighted moving average that reduces lag and improves responsiveness", Category: "Trend", Tags: []string{"trend", "moving-average", "weighted"}},
		{Id: "tema", Name: "Triple Exponential Moving Average", Acronym: "TEMA", Description: "Smoothed moving average that reduces lag", Category: "Trend", Tags: []string{"trend", "moving-average", "smoothed"}},
		{Id: "tma", Name: "Triangular Moving Average", Acronym: "TMA", Description: "Double-smoothed simple moving average", Category: "Trend", Tags: []string{"trend", "moving-average", "smoothed"}},
		{Id: "wma", Name: "Weighted Moving Average", Acronym: "WMA", Description: "Moving average that assigns more weight to recent data points", Category: "Trend", Tags: []string{"trend", "moving-average", "weighted"}},
		{Id: "sma", Name: "Simple Moving Average", Acronym: "SMA", Description: "Average of closing prices over a specified number of periods", Category: "Trend", Tags: []string{"trend", "moving-average", "simple"}},
		{Id: "dema", Name: "Double Exponential Moving Average", Acronym: "DEMA", Description: "Smoothed moving average that reduces lag", Category: "Trend", Tags: []string{"trend", "moving-average", "smoothed"}},
	}

	data := map[string]interface{}{
		"User":       user,
		"Indicators": indicators,
	}

	err := h.templates.ExecuteTemplate(w, "indicators.html", data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		logrus.WithError(err).Error("failed to execute template")
	}
}

// ListBrokers returns a list of brokers
func (h *Handler) ListBrokers(ctx context.Context) ([]models.Broker, error) {
	return h.brokerRepo.List(ctx)
}

// ListSymbols returns a list of symbols
func (h *Handler) ListSymbols(ctx context.Context) ([]models.Symbol, error) {
	symbols, err := h.symbolRepo.List(ctx)
	if err != nil {
		return nil, err
	}
	return symbols, nil
}

// ListIntervals returns a list of intervals
func (h *Handler) ListIntervals(ctx context.Context) ([]models.Interval, error) {
	intervals, err := h.intervalRepo.List(ctx)
	if err != nil {
		return nil, err
	}
	return intervals, nil
}
