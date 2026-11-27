package database

import (
	"github.com/prometheus/client_golang/prometheus"
)

// poolCollector exposes the connection pool, the usual bottleneck under load: connections in use against
// the maximum, and whether requests wait for one. Names follow the OpenTelemetry semantic conventions for
// database client connections where one exists.
type poolCollector struct {
	db *PgxAdapter

	connections   *prometheus.Desc
	maxConns      *prometheus.Desc
	acquires      *prometheus.Desc
	waits         *prometheus.Desc
	waitSeconds   *prometheus.Desc
	canceledWaits *prometheus.Desc
}

// PoolCollector reports the pool of db. It reports nothing until the pool is connected.
func PoolCollector(db *PgxAdapter) prometheus.Collector {
	return &poolCollector{
		db: db,
		connections: prometheus.NewDesc("db_client_connection_count",
			"Connections in the pool, by state.", []string{"db_client_connection_state"}, nil),
		maxConns: prometheus.NewDesc("db_client_connection_max",
			"Maximum connections the pool may open.", nil, nil),
		acquires: prometheus.NewDesc("db_client_connection_acquires_total",
			"Connections handed out by the pool.", nil, nil),
		waits: prometheus.NewDesc("db_client_connection_waits_total",
			"Acquires that waited because no connection was idle (released or newly opened).", nil, nil),
		waitSeconds: prometheus.NewDesc("db_client_connection_wait_seconds_total",
			"Total time acquires waited because no connection was idle.", nil, nil),
		canceledWaits: prometheus.NewDesc("db_client_connection_canceled_acquires_total",
			"Acquires given up before a connection was available (the request's context ended first).", nil, nil),
	}
}

func (c *poolCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.connections
	ch <- c.maxConns
	ch <- c.acquires
	ch <- c.waits
	ch <- c.waitSeconds
	ch <- c.canceledWaits
}

func (c *poolCollector) Collect(ch chan<- prometheus.Metric) {
	if c.db.Pool == nil {
		return
	}

	s := c.db.Pool.Stat()
	ch <- prometheus.MustNewConstMetric(c.connections, prometheus.GaugeValue, float64(s.AcquiredConns()), "used")
	ch <- prometheus.MustNewConstMetric(c.connections, prometheus.GaugeValue, float64(s.IdleConns()), "idle")
	ch <- prometheus.MustNewConstMetric(c.connections, prometheus.GaugeValue, float64(s.ConstructingConns()),
		"constructing")
	ch <- prometheus.MustNewConstMetric(c.maxConns, prometheus.GaugeValue, float64(s.MaxConns()))
	ch <- prometheus.MustNewConstMetric(c.acquires, prometheus.CounterValue, float64(s.AcquireCount()))
	ch <- prometheus.MustNewConstMetric(c.waits, prometheus.CounterValue, float64(s.EmptyAcquireCount()))
	ch <- prometheus.MustNewConstMetric(c.waitSeconds, prometheus.CounterValue, s.EmptyAcquireWaitTime().Seconds())
	ch <- prometheus.MustNewConstMetric(c.canceledWaits, prometheus.CounterValue, float64(s.CanceledAcquireCount()))
}
