package handler

import (
	"context"
	"net/http"
	"strings"
	"text/template"

	"github.com/dejavu-project/services/apollo/pkg/repositories"
	"github.com/dejavu-project/services/artemis/pkg/models"
	artemisRepo "github.com/dejavu-project/services/artemis/pkg/repositories"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/sirupsen/logrus"
)

type Handler struct {
	templates    *template.Template
	Mux          *http.ServeMux
	userRepo     repositories.UserRepository
	backtestRepo artemisRepo.BacktestRepository
	ctx          context.Context
}

func NewHandler(userRepo repositories.UserRepository, backtestRepo artemisRepo.BacktestRepository) *Handler {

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

	h := &Handler{
		templates:    template.Must(tmpl.ParseGlob("services/apollo/internal/templates/*.html")),
		userRepo:     userRepo,
		backtestRepo: backtestRepo,
		ctx:          context.Background(),
	}

	h.Mux = http.NewServeMux()

	// Route handlers
	h.Mux.HandleFunc("/", h.OverviewHandler)
	h.Mux.HandleFunc("/chart", h.ChartHandler)
	h.Mux.HandleFunc("/backtests", h.BacktestsHandler)
	h.Mux.HandleFunc("/backtests/", h.BacktestHandler)

	// Static files
	fs := http.FileServer(http.Dir("services/apollo/internal/static"))
	h.Mux.Handle("/static/", http.StripPrefix("/static/", fs))

	return h
}

// OverviewHandler renders the `overview.html` template
func (h *Handler) OverviewHandler(w http.ResponseWriter, r *http.Request) {
	// Get the user information
	user, err := h.userRepo.GetById(h.ctx, 1)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		logrus.WithError(err).Error("failed to get user")
	}

	data := map[string]interface{}{
		"User": user,
	}

	err = h.templates.ExecuteTemplate(w, "overview.html", data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		logrus.WithError(err).Error("failed to execute template")
	}
}

// ChartHandler renders the `chart.html` template
func (h *Handler) ChartHandler(w http.ResponseWriter, r *http.Request) {
	// Get the user information
	user, err := h.userRepo.GetById(h.ctx, 1)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		logrus.WithError(err).Error("failed to get user")
	}

	data := map[string]interface{}{
		"User": user,
	}

	err = h.templates.ExecuteTemplate(w, "chart.html", data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		logrus.WithError(err).Error("failed to execute template")
	}
}

// BacktestsHandler renders the `backtests.html` template
func (h *Handler) BacktestsHandler(w http.ResponseWriter, r *http.Request) {
	// Get the user information
	user, err := h.userRepo.GetById(h.ctx, 1)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		logrus.WithError(err).Error("failed to get user")
	}

	// Get backtests
	backtests, err := h.backtestRepo.List(h.ctx)
	if err != nil {
		logrus.WithError(err).Error("failed to get backtests")
		backtests = []models.Backtest{}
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

	// Get the user information
	user, err := h.userRepo.GetById(h.ctx, 1)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		logrus.WithError(err).Error("failed to get user")
		return
	}

	// Get the specific backtest
	backtest, err := h.backtestRepo.GetById(h.ctx, backtestId)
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
