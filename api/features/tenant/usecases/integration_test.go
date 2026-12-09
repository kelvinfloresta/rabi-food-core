package usecases_test

import (
	"net/http"
	"testing"

	"github.com/Rabi-IT/rabi-food-core/fixtures"
	"github.com/Rabi-IT/rabi-food-core/libs/errs"
	"github.com/Rabi-IT/rabi-food-core/libs/http/middlewares"

	"github.com/stretchr/testify/suite"
)

type TestSuite struct {
	suite.Suite

	app *fixtures.Api
}

func (t *TestSuite) SetupSuite() {
	t.app = fixtures.NewApi()
	t.app.Start(t.T())
}

func (t *TestSuite) SetupSubTest() {
	fixtures.CleanDatabase(t.T())
}

func (t *TestSuite) TearDownSuite() {
	t.app.Stop(t.T())
}

func TestMySuite(t *testing.T) {
	suite.Run(t, new(TestSuite))
}

func (t *TestSuite) Test_TenantIntegration_EnrollCustomer() {
	t.Run("should enroll a customer to a tenant", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)

		customerID := fixtures.Auth.SignUp(t.T(), &fixtures.SignUpInput{
			Email:    "customer@email.com",
			Password: "password123",
			Name:     "Customer",
			Phone:    "11988888888",
			TaxID:    "12345678901",
		})
		customerClient := fixtures.HTTP.NewClient(t.T(), fixtures.RequestContext{Token: fixtures.Auth.UserToken(t.T(), customerID)})

		customerClient.POST(fixtures.Tenant.URI + tenant.ID + "/enroll-customers").
			Expect().Status(http.StatusNoContent)
	})

	t.Run("should be idempotent", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)

		customerID := fixtures.Auth.SignUp(t.T(), &fixtures.SignUpInput{
			Email:    "customer@email.com",
			Password: "password123",
			Name:     "Customer",
			Phone:    "11988888888",
			TaxID:    "12345678901",
		})
		customerClient := fixtures.HTTP.NewClient(t.T(), fixtures.RequestContext{Token: fixtures.Auth.UserToken(t.T(), customerID)})

		for range 2 {
			customerClient.POST(fixtures.Tenant.URI + tenant.ID + "/enroll-customers").
				Expect().Status(http.StatusNoContent)
		}
	})
}

func (t *TestSuite) Test_TenantIntegration_Create() {
	t.Run("should create tenant with owner as member", func() {
		tenant := fixtures.Tenant.Create(t.T(), &fixtures.TenantCreateInput{
			Name:         "My Tenant",
			UserName:     "Owner Name",
			UserPhone:    "11999999999",
			UserEmail:    "owner@email.com",
			UserPassword: "password123",
			UserTaxID:    "12345678901",
		})

		ownerClient := fixtures.HTTP.NewClient(t.T(), fixtures.Auth.TenantOwnerAuth(t.T(), tenant.ID, tenant.UserID))

		ownerClient.GET(fixtures.Tenant.URI + "me").
			Expect().Status(http.StatusOK).
			JSON().Object().
			ContainsSubset(map[string]any{
				"id":   tenant.ID,
				"name": "My Tenant",
			})
	})

	t.Run("should fail if name is missing", func() {
		userID := fixtures.Auth.SignUp(t.T(), &fixtures.SignUpInput{
			Email:    "owner@email.com",
			Password: "password123",
			Name:     "Owner Name",
			Phone:    "11999999999",
			TaxID:    "12345678901",
		})
		userClient := fixtures.HTTP.NewClient(t.T(), fixtures.RequestContext{Token: fixtures.Auth.UserToken(t.T(), userID)})

		response := new(middlewares.ValidationErrorResponse)
		userClient.POST("/tenant").
			WithJSON(map[string]string{"name": ""}).
			Expect().Status(http.StatusBadRequest).
			JSON().Decode(response)

		t.Len(response.Errors, 1)
		t.Equal("name", response.Errors[0].Field)
		t.Equal("required", response.Errors[0].Tag)
	})

	t.Run("should keep the language sent, or default to pt-BR", func() {
		fixtures.Tenant.Create(t.T(), &fixtures.TenantCreateInput{
			Name:         "Bakery",
			Language:     "en-US",
			Timezone:     "America/Montevideo",
			UserName:     "Owner Name",
			UserPhone:    "11999999999",
			UserEmail:    "owner@email.com",
			UserPassword: "password123",
			UserTaxID:    "12345678901",
		})
		fixtures.Tenant.Create(t.T(), &fixtures.TenantCreateInput{
			Name:         "Padaria",
			UserName:     "Other Owner",
			UserPhone:    "11999999999",
			UserEmail:    "other@email.com",
			UserPassword: "password123",
			UserTaxID:    "12345678902",
		})

		client := fixtures.HTTP.DefaultClient(t.T())
		client.GET(fixtures.Tenant.URI + "slug/bakery").
			Expect().Status(http.StatusOK).
			JSON().Object().ContainsSubset(map[string]any{"language": "en-US"})
		client.GET(fixtures.Tenant.URI + "slug/padaria").
			Expect().Status(http.StatusOK).
			JSON().Object().ContainsSubset(map[string]any{"language": "pt-BR"})
	})

	t.Run("should return 400 for an unknown language or timezone", func() {
		userID := fixtures.Auth.SignUp(t.T(), &fixtures.SignUpInput{
			Email:    "owner@email.com",
			Password: "password123",
			Name:     "Owner Name",
			Phone:    "11999999999",
			TaxID:    "12345678901",
		})
		userClient := fixtures.HTTP.NewClient(t.T(), fixtures.RequestContext{Token: fixtures.Auth.UserToken(t.T(), userID)})

		response := new(middlewares.ValidationErrorResponse)
		userClient.POST("/tenant").
			WithJSON(map[string]string{"name": "Bakery", "language": "not a language", "timezone": "Mars/Olympus"}).
			Expect().Status(http.StatusBadRequest).
			JSON().Decode(response)

		t.Len(response.Errors, 2)
		t.Equal("language", response.Errors[0].Field)
		t.Equal("bcp47_language_tag", response.Errors[0].Tag)
		t.Equal("timezone", response.Errors[1].Field)
		t.Equal("timezone", response.Errors[1].Tag)
	})

	t.Run("should return 409 TENANT_SLUG_TAKEN for a name already in use", func() {
		first := fixtures.Tenant.Create(t.T(), &fixtures.TenantCreateInput{
			Name:         "Padaria Central",
			UserName:     "First Owner",
			UserPhone:    "11999999999",
			UserEmail:    "first@email.com",
			UserPassword: "password123",
			UserTaxID:    "12345678901",
		})
		userID := fixtures.Auth.SignUp(t.T(), &fixtures.SignUpInput{
			Email:    "second@email.com",
			Password: "password123",
			Name:     "Second Owner",
			Phone:    "11999999999",
			TaxID:    "12345678901",
		})
		userClient := fixtures.HTTP.NewClient(t.T(), fixtures.RequestContext{Token: fixtures.Auth.UserToken(t.T(), userID)})

		response := userClient.POST("/tenant").
			WithJSON(map[string]string{"name": "Padaria Central"}).
			Expect().Status(http.StatusConflict)

		apiErr := new(errs.ApiError)
		response.JSON().Decode(apiErr)
		t.Equal(errs.ErrTenantSlugTaken.Code, apiErr.Code)

		// The log tells the database caused it, and why, without reading the message.
		fields := fixtures.Logger.Request(t.T(), response.Header("X-Request-ID").Raw())
		t.Equal(errs.ErrTenantSlugTaken.Code, fields["error.type"])
		t.Equal("postgresql", fields["db.system.name"])
		t.Equal("23505", fields["db.response.status_code"])

		// The existing tenant keeps its data.
		firstOwnerClient := fixtures.HTTP.NewClient(t.T(), fixtures.Auth.TenantOwnerAuth(t.T(), first.ID, first.UserID))
		firstOwnerClient.GET(fixtures.Tenant.URI + "me").
			Expect().Status(http.StatusOK).
			JSON().Object().
			ContainsSubset(map[string]any{"id": first.ID, "name": "Padaria Central"})
	})

	t.Run("should return 400 INVALID_BODY for a malformed body", func() {
		userID := fixtures.Auth.SignUp(t.T(), &fixtures.SignUpInput{
			Email:    "owner@email.com",
			Password: "password123",
			Name:     "Owner Name",
			Phone:    "11999999999",
			TaxID:    "12345678901",
		})
		userClient := fixtures.HTTP.NewClient(t.T(), fixtures.RequestContext{Token: fixtures.Auth.UserToken(t.T(), userID)})

		userClient.POST("/tenant").
			WithHeader("Content-Type", "application/json").
			WithText("{not json").
			Expect().
			Status(http.StatusBadRequest).
			JSON().Object().HasValue("code", errs.ErrInvalidBody.Code)
	})
}

func (t *TestSuite) Test_TenantIntegration_GetBySlug() {
	t.Run("should find a tenant by its slug without signing in", func() {
		tenant := fixtures.Tenant.Create(t.T(), &fixtures.TenantCreateInput{
			Name:         "Padaria Central",
			UserName:     "Owner Name",
			UserPhone:    "11999999999",
			UserEmail:    "owner@email.com",
			UserPassword: "password123",
			UserTaxID:    "12345678901",
		})

		fixtures.HTTP.DefaultClient(t.T()).GET(fixtures.Tenant.URI + "slug/padaria-central").
			Expect().
			Status(http.StatusOK).
			JSON().Object().
			ContainsSubset(map[string]any{"id": tenant.ID, "name": "Padaria Central", "slug": "padaria-central"})
	})

	t.Run("should return 404 TENANT_NOT_FOUND for an unknown slug", func() {
		fixtures.HTTP.DefaultClient(t.T()).GET(fixtures.Tenant.URI+"slug/unknown").
			Expect().
			Status(http.StatusNotFound).
			JSON().Object().HasValue("code", errs.ErrTenantNotFound.Code)
	})
}

func (t *TestSuite) Test_TenantIntegration_PatchMe() {
	t.Run("should rename the tenant of the token", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)
		tenantAuth := fixtures.Auth.TenantOwnerAuth(t.T(), tenant.ID, tenant.UserID)

		ownerClient := fixtures.HTTP.NewClient(t.T(), fixtures.RequestContext{Token: tenantAuth.Token})
		ownerClient.PATCH(fixtures.Tenant.URI + "me").
			WithJSON(map[string]string{"name": "New Name"}).
			Expect().
			Status(http.StatusOK)

		t.Equal("New Name", fixtures.Tenant.GetMe(t.T(), tenantAuth.Token).Name)
	})

	t.Run("should return 403 FORBIDDEN for a customer", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)
		customer := fixtures.Auth.UserAuth(t.T(), tenant.ID, "")
		ownerToken := fixtures.Auth.TenantOwnerToken(t.T(), tenant.UserID, tenant.ID)
		before := fixtures.Tenant.GetMe(t.T(), ownerToken)

		customerClient := fixtures.HTTP.NewClient(t.T(), customer)
		customerClient.PATCH(fixtures.Tenant.URI+"me").
			WithJSON(map[string]string{"name": "New Name"}).
			Expect().
			Status(http.StatusForbidden).
			JSON().Object().HasValue("code", errs.ErrForbidden.Code)

		t.Equal(before.Name, fixtures.Tenant.GetMe(t.T(), ownerToken).Name)
	})

	t.Run("should return 400 INVALID_BODY for a malformed body", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)
		tenantAuth := fixtures.Auth.TenantOwnerAuth(t.T(), tenant.ID, tenant.UserID)

		ownerClient := fixtures.HTTP.NewClient(t.T(), fixtures.RequestContext{Token: tenantAuth.Token})
		ownerClient.PATCH(fixtures.Tenant.URI+"me").
			WithHeader("Content-Type", "application/json").
			WithText("{not json").
			Expect().
			Status(http.StatusBadRequest).
			JSON().Object().HasValue("code", errs.ErrInvalidBody.Code)
	})
}

func (t *TestSuite) Test_TenantIntegration_BackofficePaginate() {
	t.Run("should list the tenants for the backoffice", func() {
		t.T().Skip("Not covered yet")
	})

	t.Run("should return 403 FORBIDDEN for a tenant owner", func() {
		t.T().Skip("Not covered yet")
	})
}

func (t *TestSuite) Test_TenantIntegration_BackofficeGetByID() {
	t.Run("should return any tenant for the backoffice", func() {
		t.T().Skip("Not covered yet")
	})

	t.Run("should return 404 TENANT_NOT_FOUND for an unknown id", func() {
		t.T().Skip("Not covered yet")
	})
}
