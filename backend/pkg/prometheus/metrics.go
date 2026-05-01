package prometheus

import (
	"sync"

	"github.com/prometheus/client_golang/prometheus"
)

type Metrics struct {
	MethodDuration    *prometheus.HistogramVec // histogram that tracks the duration of method calls.
	MethodCount       *prometheus.CounterVec   // counter that tracks the number of method calls.
	FunctionDuration  *prometheus.HistogramVec // histogram that tracks the duration of function calls.
	CacheRequestCount *prometheus.CounterVec   // counter that tracks cache hits and misses.
}

var (
	metricsOnce sync.Once
	metrics     *Metrics
)

// GetMetrics returns a pointer to the Metrics struct which contains
// the Prometheus metrics to be used by the service. The first call to
// GetMetrics will create the metrics, and subsequent calls will return
// the same metrics.
func GetMetrics() *Metrics {
	metricsOnce.Do(func() {
		metrics = NewMetrics()
	})
	return metrics
}

var (
	buckets = []float64{
		0.005, 0.01, 0.025, 0.05, 0.1, 0.2, 0.3, 0.4, 0.5, 0.6, 0.7, 0.8,
		0.9, 1, 1.25, 1.5, 1.75, 2, 2.25, 2.5, 2.75, 3, 3.5, 4, 4.5, 5, 6,
		7, 8, 9, 10, 15, 20, 30, 40, 50, 100, 200, 300, 1000, 3600, 7200,
	}
	methodLabels = []string{
		"service",  // the name of the service being measured
		"protocol", // the protocol used (grpc, http)
		"method",   // the method or endpoint being called
		"origin",   // source or origin of the call
		"success",  // Whether the call was successful or not
	}
	functionLabels = []string{
		"service",  // the name of the service being measured
		"fucntion", // the fucntion being called
		"module",   // the module that the function is being called from
		"success",  // Whether the call was successful or not
	}
	cacheLabels = []string{
		"service", // the name of the service being measured
		"method",  // the method or endpoint that triggered the cache lookup
		"result",  // "hit" or "miss"
	}
)

// NewMetrics initializes and registers Prometheus metrics for tracking
// method and function performance. It creates histograms for method
// and function durations, and a counter for method call counts, using
// predefined buckets and labels. The metrics are registered with the
// Prometheus default registry and encapsulated in a Metrics struct
// which is returned for further use.
func NewMetrics() *Metrics {

	metrics := &Metrics{
		MethodDuration: prometheus.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "method_duration",
				Help:    "total rpc latency.",
				Buckets: buckets,
			}, methodLabels,
		),
		MethodCount: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "method_total",
				Help: "total number of rpc calls.",
			}, methodLabels),
		FunctionDuration: prometheus.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "function_duration",
				Help:    "total function latency.",
				Buckets: buckets,
			}, functionLabels,
		),
		CacheRequestCount: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "cache_requests_total",
				Help: "total number of cache lookups, labeled by result (hit or miss).",
			}, cacheLabels,
		),
	}

	prometheus.MustRegister(
		metrics.MethodDuration,
		metrics.MethodCount,
		metrics.FunctionDuration,
		metrics.CacheRequestCount,
	)
	return metrics
}
