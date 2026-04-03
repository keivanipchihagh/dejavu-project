package prometheus

import (
	"fmt"
	"net/http"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/sirupsen/logrus"
)

type Prometheus struct {
	port int
	mux  *http.ServeMux
}

// NewPrometheus returns a new Prometheus struct.
func NewPrometheus(port int) *Prometheus {
	return &Prometheus{
		port: port,
		mux:  http.NewServeMux(),
	}
}

// RunHTTPServer starts an HTTP server on the specified port to serve Prometheus metrics.
// It registers the "/metrics" endpoint using Prometheus' promhttp.Handler.
// If the server fails to start, a warning is logged with the error.
func (p *Prometheus) RunHTTPServer() {
	// Prometheus metrics endpoint
	p.mux.Handle("/metrics", promhttp.Handler())

	if err := http.ListenAndServe(fmt.Sprintf(":%d", p.port), p.mux); err != nil {
		logrus.Warn("failed to listen prometheus server: ", err)
	}
}
