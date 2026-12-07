package http_test

import (
	"net/http"
	"testing"

	"github.com/Rabi-IT/rabi-food-core/fixtures"

	"github.com/stretchr/testify/suite"
)

type MetricsSuite struct {
	suite.Suite

	app *fixtures.Api
}

func (t *MetricsSuite) SetupSuite() {
	t.app = fixtures.NewApi()
	t.app.Start(t.T())
}

func (t *MetricsSuite) TearDownSuite() {
	t.app.Stop(t.T())
}

func TestMetricsSuite(t *testing.T) {
	suite.Run(t, new(MetricsSuite))
}

// Dashboards and alerts read error rates from the request counter, so it must count the status the
// client received, not a 500 for every error.
func (t *MetricsSuite) Test_RequestCounter() {
	t.Run("should count a failed request with the status of its response", func() {
		fixtures.HTTP.DefaultClient(t.T()).
			GET("/user/me").
			Expect().
			Status(http.StatusUnauthorized)

		fixtures.HTTP.DefaultClient(t.T()).
			GET("/metrics").
			Expect().
			Status(http.StatusOK).
			Body().
			Contains(`http_requests_total{method="GET",path="/user/me",service="rabi-food-core",status_code="401"}`).
			NotContains(`http_requests_total{method="GET",path="/user/me",service="rabi-food-core",status_code="500"}`)
	})
}

// Capacity problems (memory leaks, GC pressure, CPU, an exhausted database pool) show only in these.
func (t *MetricsSuite) Test_RuntimeMetrics() {
	t.Run("should expose the runtime, process and database pool metrics", func() {
		body := fixtures.HTTP.DefaultClient(t.T()).
			GET("/metrics").
			Expect().
			Status(http.StatusOK).
			Body()

		for _, metric := range []string{
			`go_goroutines{service="rabi-food-core"}`,
			`go_memstats_heap_alloc_bytes{service="rabi-food-core"}`,
			"go_gc_duration_seconds",
			`process_cpu_seconds_total{service="rabi-food-core"}`,
			`process_resident_memory_bytes{service="rabi-food-core"}`,
			`db_client_connection_count{db_client_connection_state="used",service="rabi-food-core"}`,
			`db_client_connection_max{service="rabi-food-core"}`,
			`db_client_connection_wait_seconds_total{service="rabi-food-core"}`,
		} {
			body.Contains(metric)
		}
	})
}
