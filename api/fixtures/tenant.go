package fixtures

import (
	"context"
	"net/http"
	"testing"

	g "github.com/Rabi-IT/rabi-food-core/features/tenant/gateway"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type TenantCreateInput struct {
	Name string
	// Language and Timezone may be empty: the API takes its default.
	Language     string
	Timezone     string
	UserName     string
	UserPhone    string
	UserEmail    string
	UserPassword string
	UserTaxID    string
}

type TenantCreateOutput struct {
	ID     string
	UserID string
}

type tenantFixture struct {
	URI string
	// DEFAULT_TIMEZONE is the timezone every new tenant gets (tenant usecases, defaultTimezone).
	DEFAULT_TIMEZONE string
}

var Tenant = tenantFixture{URI: "/tenant/", DEFAULT_TIMEZONE: "America/Sao_Paulo"}

func (tenantFixture) Create(t *testing.T, input *TenantCreateInput) *TenantCreateOutput {
	t.Helper()

	body := input
	if body == nil {
		body = &TenantCreateInput{
			Name:         uuid.NewString(),
			UserName:     "UserName",
			UserPhone:    "11999999999",
			UserEmail:    uuid.NewString() + "@email.com",
			UserPassword: "password123",
			UserTaxID:    "12345678901",
		}
	}

	userID := Auth.SignUp(t, &SignUpInput{
		Email:    body.UserEmail,
		Password: body.UserPassword,
		Name:     body.UserName,
		Phone:    body.UserPhone,
		TaxID:    body.UserTaxID,
	})

	token := Auth.UserToken(t, userID)

	tenantID := HTTP.NewClient(t, RequestContext{Token: token}).
		POST("/tenant").
		WithJSON(map[string]string{"name": body.Name, "language": body.Language, "timezone": body.Timezone}).
		Expect().Status(http.StatusCreated).
		Body().Raw()

	require.NotEmpty(t, tenantID)

	return &TenantCreateOutput{ID: tenantID, UserID: userID}
}

func (tenantFixture) EnrollCustomer(t *testing.T, tenantID, token string) {
	t.Helper()

	HTTP.NewClient(t, RequestContext{Token: token}).
		POST(Tenant.URI + tenantID + "/enroll-customers").
		Expect().Status(http.StatusNoContent)
}

func (tenantFixture) GetMe(t *testing.T, token string) g.GetByIDOutput {
	t.Helper()

	found := g.GetByIDOutput{}

	obj := HTTP.NewClient(t, RequestContext{Token: token}).
		GET(Tenant.URI + "me").
		Expect().Status(http.StatusOK)

	response := obj.Raw()
	obj.JSON().Object().Decode(&found)

	err := response.Body.Close()
	require.NoError(t, err)

	return found
}

// SetTimezone writes the timezone directly: no route changes it.
func (tenantFixture) SetTimezone(t *testing.T, tenantID, timezone string) {
	t.Helper()

	_, err := testDB.Pool.Exec(context.Background(),
		"UPDATE iam.tenants SET timezone = $2 WHERE id = $1", tenantID, timezone)
	require.NoError(t, err)
}
