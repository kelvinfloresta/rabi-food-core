package http

import (
	"github.com/Rabi-IT/rabi-food-core/libs/database"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
)

// serviceName labels every series, so the runtime, process and pool series are found by the same label as
// the HTTP ones.
const serviceName = "rabi-food-core"

// NewMetricsRegistry gathers the capacity metrics: the Go runtime (heap, GC, goroutines), the process (CPU,
// resident memory, open files) and the database pool. It keeps the Go collector's default set: series are
// billed, and the full runtime/metrics set multiplies them.
func NewMetricsRegistry(db *database.PgxAdapter) *prometheus.Registry {
	registry := prometheus.NewRegistry()
	prometheus.WrapRegistererWith(prometheus.Labels{"service": serviceName}, registry).MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
		database.PoolCollector(db),
	)

	return registry
}
