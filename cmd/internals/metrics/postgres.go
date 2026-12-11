package metrics

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
)

func RegisterPoolMetrics(pool *pgxpool.Pool) {
	gauge := func(
		name string,
		help string,
		fn func(*pgxpool.Stat) float64,
	) {
		prometheus.MustRegister(
			prometheus.NewGaugeFunc(
				prometheus.GaugeOpts{
					Name: name,
					Help: help,
				},
				func() float64 {
					return fn(pool.Stat())
				},
			),
		)
	}

	counter := func(
		name string,
		help string,
		fn func(*pgxpool.Stat) float64,
	) {
		prometheus.MustRegister(
			prometheus.NewCounterFunc(
				prometheus.CounterOpts{
					Name: name,
					Help: help,
				},
				func() float64 {
					return fn(pool.Stat())
				},
			),
		)
	}

	gauge(
		"api_db_pool_connections_total",
		"Current number of pool connections.",
		func(s *pgxpool.Stat) float64 {
			return float64(s.TotalConns())
		},
	)

	gauge(
		"api_db_pool_connections_acquired",
		"Number of connections currently acquired.",
		func(s *pgxpool.Stat) float64 {
			return float64(s.AcquiredConns())
		},
	)

	gauge(
		"api_db_pool_connections_idle",
		"Number of idle connections.",
		func(s *pgxpool.Stat) float64 {
			return float64(s.IdleConns())
		},
	)

	gauge(
		"api_db_pool_connections_max",
		"Maximum number of pool connections.",
		func(s *pgxpool.Stat) float64 {
			return float64(s.MaxConns())
		},
	)

	gauge(
		"api_db_pool_connections_constructing",
		"Number of connections being established.",
		func(s *pgxpool.Stat) float64 {
			return float64(s.ConstructingConns())
		},
	)

	counter(
		"api_db_pool_acquires_total",
		"Total successful connection acquisitions.",
		func(s *pgxpool.Stat) float64 {
			return float64(s.AcquireCount())
		},
	)

	counter(
		"api_db_pool_empty_acquires_total",
		"Successful acquisitions that waited for a connection.",
		func(s *pgxpool.Stat) float64 {
			return float64(s.EmptyAcquireCount())
		},
	)

	counter(
		"api_db_pool_canceled_acquires_total",
		"Total canceled connection acquisitions.",
		func(s *pgxpool.Stat) float64 {
			return float64(s.CanceledAcquireCount())
		},
	)

	counter(
		"api_db_pool_acquire_duration_seconds_total",
		"Cumulative duration of successful acquisitions.",
		func(s *pgxpool.Stat) float64 {
			return s.AcquireDuration().Seconds()
		},
	)
}