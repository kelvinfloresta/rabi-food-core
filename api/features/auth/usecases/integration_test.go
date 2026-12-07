package usecases_test

import (
	"net/http"
	"testing"

	"github.com/Rabi-IT/rabi-food-core/features/auth/usecases"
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

func (t *TestSuite) Test_AuthIntegration_UserPaginate() {
	t.Run("GET /user should not be accessible by regular users", func() {
		userID := fixtures.Auth.SignUp(t.T(), &fixtures.SignUpInput{
			Email:    "user@email.com",
			Password: "password123",
			Name:     "Regular User",
			Phone:    "11988888888",
			TaxID:    "12345678901",
		})
		userClient := fixtures.HTTP.NewClient(t.T(), fixtures.RequestContext{Token: fixtures.Auth.UserToken(t.T(), userID)})

		userClient.GET("/user").
			Expect().Status(http.StatusNotFound)
	})
}

// Every token failure on a protected route must be a 401 with the INVALID_TOKEN code. jwtware's
// default handler returns 400 for a missing token only because of a casing bug, so the API sets
// its own handler and these cases pin it down.
func (t *TestSuite) Test_AuthIntegration_ProtectedRouteToken() {
	cases := map[string]string{
		"without Authorization header":       "",
		"with an empty bearer token":         "Bearer ",
		"with another auth scheme":           "Basic dXNlcjpwYXNz",
		"with a token that is not a JWT":     "Bearer not-a-jwt",
		"with a token signed by another key": "Bearer " + foreignToken,
	}

	for name, authorization := range cases {
		t.Run("should return 401 INVALID_TOKEN "+name, func() {
			req := fixtures.HTTP.DefaultClient(t.T()).GET("/user/me")
			if authorization != "" {
				req = req.WithHeader("Authorization", authorization)
			}

			err := new(errs.ApiError)
			req.Expect().
				Status(http.StatusUnauthorized).
				JSON().Decode(err)

			t.Equal(errs.ErrInvalidToken.Code, err.Code)
		})
	}
}

func (t *TestSuite) Test_AuthIntegration_SwitchTenant() {
	t.Run("should give a member a token that acts as the tenant", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)

		userClient := fixtures.HTTP.NewClient(t.T(), fixtures.RequestContext{Token: fixtures.Auth.UserToken(t.T(), tenant.UserID)})
		scopedToken := userClient.POST("/auth/tenant/switch").
			WithJSON(map[string]string{"tenantId": tenant.ID}).
			Expect().
			Status(http.StatusOK).
			JSON().Object().Value("accessToken").String().NotEmpty().Raw()

		ownerClient := fixtures.HTTP.NewClient(t.T(), fixtures.RequestContext{Token: scopedToken})
		ownerClient.GET("/tenant/me").
			Expect().
			Status(http.StatusOK).
			JSON().Object().HasValue("id", tenant.ID)
	})

	t.Run("should return 403 FORBIDDEN to a user who is not a member", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)
		outsider := fixtures.Auth.UserAuth(t.T(), tenant.ID, "")

		outsiderClient := fixtures.HTTP.NewClient(t.T(), fixtures.RequestContext{Token: outsider.Token})
		outsiderClient.POST("/auth/tenant/switch").
			WithJSON(map[string]string{"tenantId": tenant.ID}).
			Expect().
			Status(http.StatusForbidden).
			JSON().Object().HasValue("code", errs.ErrForbidden.Code)
	})

	t.Run("should return 400 INVALID_BODY for a malformed body", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)

		userClient := fixtures.HTTP.NewClient(t.T(), fixtures.RequestContext{Token: fixtures.Auth.UserToken(t.T(), tenant.UserID)})
		userClient.POST("/auth/tenant/switch").
			WithHeader("Content-Type", "application/json").
			WithText("{not json").
			Expect().
			Status(http.StatusBadRequest).
			JSON().Object().HasValue("code", errs.ErrInvalidBody.Code)
	})
}

// The request log is what tells which tenant a customer was using when something failed.
func (t *TestSuite) Test_AuthIntegration_RequestLog() {
	t.Run("should log the tenant selected in the X-Tenant-ID header", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)

		visitorClient := fixtures.HTTP.NewClient(t.T(), fixtures.RequestContext{TenantID: tenant.ID})
		requestID := visitorClient.GET("/category").
			Expect().
			Status(http.StatusOK).
			Header("X-Request-ID").NotEmpty().Raw()

		fields := fixtures.Logger.Request(t.T(), requestID)
		t.Equal(tenant.ID, fields["selected_tenant_id"])
	})

	t.Run("should log the tenant a member acts for", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)
		owner := fixtures.Auth.TenantOwnerAuth(t.T(), tenant.ID, tenant.UserID)

		ownerClient := fixtures.HTTP.NewClient(t.T(), fixtures.RequestContext{Token: owner.Token})
		requestID := ownerClient.GET("/tenant/me").
			Expect().
			Status(http.StatusOK).
			Header("X-Request-ID").NotEmpty().Raw()

		fields := fixtures.Logger.Request(t.T(), requestID)
		t.Equal(tenant.ID, fields["member_tenant_id"])
	})

	t.Run("should not log a member tenant for a customer", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)
		customer := fixtures.Auth.UserAuth(t.T(), tenant.ID, "")

		customerClient := fixtures.HTTP.NewClient(t.T(), customer)
		requestID := customerClient.GET("/user/me").
			Expect().
			Status(http.StatusOK).
			Header("X-Request-ID").NotEmpty().Raw()

		fields := fixtures.Logger.Request(t.T(), requestID)
		t.NotContains(fields, "member_tenant_id")
	})

	t.Run("should not log a selected tenant without the header", func() {
		requestID := fixtures.HTTP.DefaultClient(t.T()).
			GET("/tenant/slug/unknown").
			Expect().
			Header("X-Request-ID").NotEmpty().Raw()

		fields := fixtures.Logger.Request(t.T(), requestID)
		t.NotContains(fields, "selected_tenant_id")
	})
}

// foreignToken is a valid HS256 JWT signed with a key other than AUTH_SECRET.
const foreignToken = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIn0.dozjgNryP4J3jVmNHl0w5N_XgL0n3I9PlFUP0THsR8U"

func (t *TestSuite) Test_AuthIntegration_RefreshScoped() {
	t.Run("should renew a member's token that acts as the tenant", func() {
		tenant := fixtures.Tenant.Create(t.T(), &fixtures.TenantCreateInput{
			Name:         "My Tenant",
			UserName:     "Owner Name",
			UserPhone:    "11999999999",
			UserEmail:    "owner@email.com",
			UserPassword: "password123",
			UserTaxID:    "12345678901",
		})
		signedIn := fixtures.Auth.SignIn(t.T(), "owner@email.com", "password123")

		scopedToken := fixtures.HTTP.DefaultClient(t.T()).POST("/auth/refresh-scoped").
			WithJSON(usecases.RefreshScopedInput{RefreshToken: signedIn.RefreshToken, TenantID: tenant.ID}).
			Expect().
			Status(http.StatusOK).
			JSON().Object().Value("accessToken").String().NotEmpty().Raw()

		ownerClient := fixtures.HTTP.NewClient(t.T(), fixtures.RequestContext{Token: scopedToken})
		ownerClient.GET("/tenant/me").
			Expect().
			Status(http.StatusOK).
			JSON().Object().HasValue("id", tenant.ID)
	})

	t.Run("should not renew a token for a tenant the user is not a member of", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)
		fixtures.Auth.SignUp(t.T(), &fixtures.SignUpInput{
			Email:    "outsider@email.com",
			Password: "password123",
			Name:     "Outsider",
			Phone:    "11988888888",
			TaxID:    "12345678901",
		})
		signedIn := fixtures.Auth.SignIn(t.T(), "outsider@email.com", "password123")

		fixtures.HTTP.DefaultClient(t.T()).POST("/auth/refresh-scoped").
			WithJSON(usecases.RefreshScopedInput{RefreshToken: signedIn.RefreshToken, TenantID: tenant.ID}).
			Expect().
			Status(http.StatusForbidden).
			JSON().Object().HasValue("code", errs.ErrForbidden.Code)
	})

	t.Run("should return 401 INVALID_REFRESH_TOKEN for a refresh token GoTrue does not know", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)

		fixtures.HTTP.DefaultClient(t.T()).POST("/auth/refresh-scoped").
			WithJSON(usecases.RefreshScopedInput{RefreshToken: "unknown", TenantID: tenant.ID}).
			Expect().
			Status(http.StatusUnauthorized).
			JSON().Object().HasValue("code", errs.ErrInvalidRefreshToken.Code)
	})

	t.Run("should return 400 VALIDATION_ERROR when tenantId is not a uuid", func() {
		response := new(middlewares.ValidationErrorResponse)
		fixtures.HTTP.DefaultClient(t.T()).POST("/auth/refresh-scoped").
			WithJSON(usecases.RefreshScopedInput{RefreshToken: "any", TenantID: "not-a-uuid"}).
			Expect().
			Status(http.StatusBadRequest).
			JSON().Decode(response)

		t.Len(response.Errors, 1)
		t.Equal("tenantId", response.Errors[0].Field)
		t.Equal("uuid", response.Errors[0].Tag)
	})

	t.Run("should return 400 INVALID_BODY for a malformed body", func() {
		fixtures.HTTP.DefaultClient(t.T()).POST("/auth/refresh-scoped").
			WithHeader("Content-Type", "application/json").
			WithText("{not json").
			Expect().
			Status(http.StatusBadRequest).
			JSON().Object().HasValue("code", errs.ErrInvalidBody.Code)
	})
}

// RequireSelectedTenant is shared by every customer route, so one route covers it.
func (t *TestSuite) Test_AuthIntegration_SelectedTenant() {
	t.Run("should return 400 MISSING_TENANT_ID when a customer route has no X-Tenant-ID", func() {
		customer := fixtures.Auth.UserAuth(t.T(), "", "")

		customerClient := fixtures.HTTP.NewClient(t.T(), customer)
		customerClient.GET(fixtures.Product.URI+"catalog").
			Expect().
			Status(http.StatusBadRequest).
			JSON().Object().HasValue("code", errs.ErrMissingTenantID.Code)
	})
}

func (t *TestSuite) Test_AuthIntegration_UserMe() {
	t.Run("should update the session user's data and read it back", func() {
		userID := fixtures.Auth.SignUp(t.T(), nil)
		userClient := fixtures.HTTP.NewClient(t.T(), fixtures.RequestContext{Token: fixtures.Auth.UserToken(t.T(), userID)})

		userClient.PATCH("/user/me").
			WithJSON(usecases.PatchInput{Name: new("New Name"), City: new("Recife")}).
			Expect().
			Status(http.StatusNoContent)

		userClient.GET("/user/me").
			Expect().
			Status(http.StatusOK).
			JSON().Object().
			ContainsSubset(map[string]any{"id": userID, "name": "New Name", "city": "Recife"})
	})

	t.Run("should return 400 VALIDATION_ERROR for an invalid email", func() {
		userID := fixtures.Auth.SignUp(t.T(), nil)
		userClient := fixtures.HTTP.NewClient(t.T(), fixtures.RequestContext{Token: fixtures.Auth.UserToken(t.T(), userID)})

		response := new(middlewares.ValidationErrorResponse)
		userClient.PATCH("/user/me").
			WithJSON(map[string]string{"email": "not-an-email"}).
			Expect().
			Status(http.StatusBadRequest).
			JSON().Decode(response)

		t.Len(response.Errors, 1)
		t.Equal("email", response.Errors[0].Field)
		t.Equal("email", response.Errors[0].Tag)
	})

	t.Run("should return 400 INVALID_BODY for a malformed body", func() {
		userID := fixtures.Auth.SignUp(t.T(), nil)
		userClient := fixtures.HTTP.NewClient(t.T(), fixtures.RequestContext{Token: fixtures.Auth.UserToken(t.T(), userID)})

		userClient.PATCH("/user/me").
			WithHeader("Content-Type", "application/json").
			WithText("{not json").
			Expect().
			Status(http.StatusBadRequest).
			JSON().Object().HasValue("code", errs.ErrInvalidBody.Code)
	})
}

func (t *TestSuite) Test_AuthIntegration_SignIn() {
	t.Run("should return the token pair for valid credentials", func() {
		t.T().Skip("Not covered yet: only exercised indirectly by fixtures.Auth.SignIn")
	})

	t.Run("should return 401 INVALID_CREDENTIALS for a wrong password", func() {
		t.T().Skip("Not covered yet")
	})
}

func (t *TestSuite) Test_AuthIntegration_Refresh() {
	t.Run("should renew the sign-in token", func() {
		t.T().Skip("Not covered yet")
	})

	t.Run("should return 401 INVALID_REFRESH_TOKEN for an unknown refresh token", func() {
		t.T().Skip("Not covered yet")
	})
}

func (t *TestSuite) Test_AuthIntegration_SignOut() {
	t.Run("should revoke the session's refresh token", func() {
		t.T().Skip("Not covered yet")
	})
}

func (t *TestSuite) Test_AuthIntegration_OTP() {
	t.Run("should sign in with a code sent by email", func() {
		t.T().Skip("Not covered yet: needs a way to read the email GoTrue sends")
	})

	t.Run("should reject a wrong code", func() {
		t.T().Skip("Not covered yet: needs a way to read the email GoTrue sends")
	})
}
