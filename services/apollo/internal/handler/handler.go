package handler

import (
	"context"
	"net/http"
	"text/template"

	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/services/apollo/pkg/repositories"
	artemisRepo "github.com/dejavu-project/services/artemis/pkg/repositories"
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

	h := &Handler{
		templates:    template.Must(template.ParseGlob("services/apollo/internal/templates/*.html")),
		userRepo:     userRepo,
		backtestRepo: backtestRepo,
		ctx:          context.Background(),
	}

	h.Mux = http.NewServeMux()

	// Route handlers
	h.Mux.HandleFunc("/", h.OverviewHandler)
	h.Mux.HandleFunc("/chart", h.ChartHandler)
	h.Mux.HandleFunc("/backtests", h.BacktestsHandler)

	// Static files
	fs := http.FileServer(http.Dir("services/apollo/internal/static"))
	h.Mux.Handle("/static/", http.StripPrefix("/static/", fs))

	return h
}

// OverviewHandler renders the `overview.html` template
func (h *Handler) OverviewHandler(w http.ResponseWriter, r *http.Request) {
	// Get the user information
	user, err := h.userRepo.GetByID(h.ctx, 1)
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
	user, err := h.userRepo.GetByID(h.ctx, 1)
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
	user, err := h.userRepo.GetByID(h.ctx, 1)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		logrus.WithError(err).Error("failed to get user")
	}

	backtests, err := h.backtestRepo.List(h.ctx, postgres.Fields{})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		logrus.WithError(err).Error("failed to get backtests")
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
