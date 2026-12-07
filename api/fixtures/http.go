package fixtures

import (
	"testing"

	"github.com/gavv/httpexpect/v2"
)

type httpFixture struct{}

var HTTP = httpFixture{}

// DefaultClient sends no credentials: for anonymous requests and for tests about the headers
// themselves. ApiURL is read on each call because it is assigned only when the environment starts.
func (httpFixture) DefaultClient(t *testing.T) *httpexpect.Expect {
	t.Helper()

	return httpexpect.WithConfig(httpexpect.Config{
		TestName: t.Name(),
		BaseURL:  ApiURL,
		Reporter: httpexpect.NewRequireReporter(t),
		Printers: []httpexpect.Printer{
			httpexpect.NewCompactPrinter(t),
		},
	})
}

// NewClient acts as one user: every request carries auth's token (Authorization) and tenant
// (X-Tenant-ID), each only when set, so an empty Token is an anonymous visitor of TenantID.
func (h httpFixture) NewClient(t *testing.T, auth RequestContext) *httpexpect.Expect {
	t.Helper()

	return h.DefaultClient(t).Builder(func(req *httpexpect.Request) {
		if auth.Token != "" {
			req.WithHeader("Authorization", "Bearer "+auth.Token)
		}
		if auth.TenantID != "" {
			req.WithHeader("X-Tenant-ID", auth.TenantID)
		}
	})
}
