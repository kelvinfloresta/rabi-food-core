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
		fixtures.DefaultHTTP(t.T()).
			GET("/user/me").
			Expect().
			Status(http.StatusUnauthorized)

		fixtures.DefaultHTTP(t.T()).
			GET("/metrics").
			Expect().
			Status(http.StatusOK).
			Body().
			Contains(`http_requests_total{method="GET",path="/user/me",service="rabi-food-core",status_code="401"}`).
			NotContains(`http_requests_total{method="GET",path="/user/me",service="rabi-food-core",status_code="500"}`)
	})
}
