package metrics

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
)


type PoolCollector struct{
    pool *pgxpool.Pool

    MaxConns          *prometheus.Desc
    TotalConns        *prometheus.Desc
    AcquiredCount     *prometheus.Desc
    AcquiredConns     *prometheus.Desc
    IdleConns         *prometheus.Desc
    ConstructingConns *prometheus.Desc
}


func NewPoolCollector(pool *pgxpool.Pool) *PoolCollector{
    return &PoolCollector{
        pool: pool,
        MaxConns: prometheus.NewDesc(
            "pgxpool_max_connections",
            "Number of maximum connections.",
            nil, nil,
        ),
        TotalConns: prometheus.NewDesc(
            "pgxpool_total_connections",
            "Number of total connections (acquired + idle + constructing).",
            nil, nil,
        ),
        AcquiredCount: prometheus.NewDesc(
            "pgxpool_acquired_connections_count",
            "Number of current acquired connections.",
            nil, nil,
        ),
        AcquiredConns: prometheus.NewDesc(
            "pgxpool_acquired_connections",
            "Number of total acquired connections.",
            nil, nil,
        ),
        IdleConns: prometheus.NewDesc(
            "pgxpool_idle_connections",
            "Number of current idle connections.",
            nil, nil,
        ),
        ConstructingConns: prometheus.NewDesc(
            "pgxpool_constructing_connections",
            "Number of current conns with construction in progress.",
            nil, nil,
        ),
    }
}

func (c *PoolCollector) Describe(
    ch chan<- *prometheus.Desc,
){
    ch <- c.MaxConns
    ch <- c.TotalConns
    ch <- c.AcquiredConns
    ch <- c.IdleConns
    ch <- c.ConstructingConns
}

func (c *PoolCollector) Collect(
    ch chan<- prometheus.Metric,
){
    stats := c.pool.Stat()

    ch <- prometheus.MustNewConstMetric(
        c.MaxConns,
        prometheus.GaugeValue,
        float64(stats.MaxConns()),
    )

    ch <- prometheus.MustNewConstMetric(
        c.TotalConns,
        prometheus.GaugeValue,
        float64(stats.TotalConns()),
    )

    ch <- prometheus.MustNewConstMetric(
        c.AcquiredCount,
        prometheus.CounterValue,
        float64(stats.AcquireCount()),
    )

    ch <- prometheus.MustNewConstMetric(
        c.AcquiredConns,
        prometheus.GaugeValue,
        float64(stats.AcquiredConns()),
    )

    ch <- prometheus.MustNewConstMetric(
        c.IdleConns,
        prometheus.GaugeValue,
        float64(stats.IdleConns()),
    )

    ch <- prometheus.MustNewConstMetric(
        c.ConstructingConns,
        prometheus.GaugeValue,
        float64(stats.ConstructingConns()),
    )
}


func RegisterPgxpoolMetrics(pool *pgxpool.Pool) {
    Reg.MustRegister(NewPoolCollector(pool))
}