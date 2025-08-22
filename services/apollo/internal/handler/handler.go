package handler

import (
	"net/http"
	"text/template"

	"github.com/sirupsen/logrus"
)

type Handler struct {
	templates *template.Template
	Mux       *http.ServeMux
}

func NewHandler() *Handler {

	h := &Handler{
		templates: template.Must(template.ParseGlob("services/apollo/internal/templates/*.html")),
	}

	h.Mux = http.NewServeMux()

	// Route handlers
	h.Mux.HandleFunc("/", h.IndexHandler)
	h.Mux.HandleFunc("/chart", h.ChartHandler)

	// Static files
	fs := http.FileServer(http.Dir("services/apollo/internal/static"))
	h.Mux.Handle("/static/", http.StripPrefix("/static/", fs))

	return h
}

// IndexHandler renders the `index.html` template
func (h *Handler) IndexHandler(w http.ResponseWriter, r *http.Request) {
	data := map[string]string{}
	err := h.templates.ExecuteTemplate(w, "index.html", data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		logrus.WithError(err).Error("failed to execute template")
	}
}

// ChartHandler renders the `chart.html` template
func (h *Handler) ChartHandler(w http.ResponseWriter, r *http.Request) {
	data := map[string]string{}
	err := h.templates.ExecuteTemplate(w, "chart.html", data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		logrus.WithError(err).Error("failed to execute template")
	}
}
