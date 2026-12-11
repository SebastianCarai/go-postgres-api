package metrics

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	httpRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "api_http_requests_total",
			Help: "Total number of HTTP requests.",
		},
		[]string{"route", "method", "code"},
	)

	httpRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name: "api_http_request_duration_seconds",
			Help: "HTTP request duration in seconds.",
			Buckets: []float64{
				0.001,
				0.005,
				0.01,
				0.025,
				0.05,
				0.1,
				0.25,
				0.5,
				0.75,
				1,
				2,
				5,
				10,
			},
		},
		[]string{"route", "method", "code"},
	)

	httpRequestsInFlight = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "api_http_requests_in_flight",
			Help: "Number of HTTP requests currently being processed.",
		},
	)
)

func InstrumentHandler(
	route string,
	handler http.Handler,
) http.Handler {

	labels := prometheus.Labels{
		"route": route,
	}

	return promhttp.InstrumentHandlerInFlight(
		httpRequestsInFlight,
		promhttp.InstrumentHandlerDuration(
			httpRequestDuration.MustCurryWith(labels),
			promhttp.InstrumentHandlerCounter(
				httpRequestsTotal.MustCurryWith(labels),
				handler,
			),
		),
	)
}