package usecases_test

import (
	"net/http"
	"testing"

	product_gateway "github.com/Rabi-IT/rabi-food-core/features/product/gateway"
	"github.com/Rabi-IT/rabi-food-core/fixtures"
	"github.com/Rabi-IT/rabi-food-core/libs/database"
	"github.com/Rabi-IT/rabi-food-core/libs/errs"

	"github.com/gavv/httpexpect/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/suite"
)

type TestSuite struct {
	suite.Suite

	api *fixtures.Api
}

func (t *TestSuite) SetupSuite() {
	t.api = fixtures.NewApi()
	t.api.Start(t.T())
}

func (t *TestSuite) SetupSubTest() {
	fixtures.CleanDatabase(t.T())
}

func (t *TestSuite) TearDownSuite() {
	t.api.Stop(t.T())
}

func TestMySuite(t *testing.T) {
	suite.Run(t, new(TestSuite))
}

func (t *TestSuite) Test_ProductIntegration_Create() {
	t.Run("should reject a category that is not an ID", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)
		tenantAuth := fixtures.Auth.TenantOwnerAuth(t.T(), tenant.ID, tenant.UserID)

		ownerClient := fixtures.HTTP.NewClient(t.T(), fixtures.RequestContext{Token: tenantAuth.Token})
		ownerClient.POST(fixtures.Product.URI).
			WithJSON(product_gateway.CreateInput{
				Name: "Name", CategoryID: "not-an-id", Unit: "Unit", Price: 100, IsActive: true,
			}).
			Expect().
			Status(http.StatusBadRequest)
	})

	t.Run("should not create a product in another tenant's category", func() {
		anotherTenant := fixtures.Tenant.Create(t.T(), nil)
		anotherTenantAuth := fixtures.Auth.TenantOwnerAuth(t.T(), anotherTenant.ID, anotherTenant.UserID)
		anotherCategoryID := fixtures.Category.Create(t.T(), nil, anotherTenantAuth)

		tenant := fixtures.Tenant.Create(t.T(), nil)
		tenantAuth := fixtures.Auth.TenantOwnerAuth(t.T(), tenant.ID, tenant.UserID)

		ownerClient := fixtures.HTTP.NewClient(t.T(), fixtures.RequestContext{Token: tenantAuth.Token})
		ownerClient.POST(fixtures.Product.URI).
			WithJSON(product_gateway.CreateInput{
				Name: "Name", CategoryID: anotherCategoryID, Unit: "Unit", Price: 100, IsActive: true,
			}).
			Expect().
			Status(errs.ErrProductCreateFailed.Status).
			JSON().Object().HasValue("code", errs.ErrProductCreateFailed.Code)
	})

	t.Run("should be able to create", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)
		tenantAuth := fixtures.Auth.TenantOwnerAuth(t.T(), tenant.ID, tenant.UserID)
		categoryID := fixtures.Category.Create(t.T(), nil, tenantAuth)

		body := product_gateway.CreateInput{
			Name:        "Name",
			Photo:       "http://example.com/photo.png",
			Description: "Description",
			CategoryID:  categoryID,
			Unit:        "Unit",
			Price:       100,
			IsActive:    true,
		}

		ownerClient := fixtures.HTTP.NewClient(t.T(), fixtures.RequestContext{Token: tenantAuth.Token})
		ownerClient.POST(fixtures.Product.URI).
			WithJSON(body).
			Expect().
			Status(http.StatusCreated).
			Body().NotEmpty()
	})

	t.Run("should use session TenantID, ignoring tenantID in body", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)
		tenantAuth := fixtures.Auth.TenantOwnerAuth(t.T(), tenant.ID, tenant.UserID)
		categoryID := fixtures.Category.Create(t.T(), nil, tenantAuth)

		anotherTenant := fixtures.Tenant.Create(t.T(), nil)
		body := product_gateway.CreateInput{
			TenantID:    anotherTenant.ID,
			Name:        "Name",
			Description: "Description",
			CategoryID:  categoryID,
			Price:       100,
		}

		productID := fixtures.Product.Create(t.T(), &body, tenantAuth)

		productFound, httpStatus := fixtures.Product.GetByID(t.T(), productID)
		t.Equal(http.StatusOK, httpStatus)
		t.Equal(tenant.ID, productFound.TenantID)
	})

	t.Run("should not be able to create as a regular user", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)
		userAuth := fixtures.Auth.UserAuth(t.T(), tenant.ID, tenant.UserID)
		tenantAuth := fixtures.Auth.TenantOwnerAuth(t.T(), tenant.ID, tenant.UserID)
		categoryID := fixtures.Category.Create(t.T(), nil, tenantAuth)

		body := product_gateway.CreateInput{
			Name:        "Name",
			Description: "Description",
			CategoryID:  categoryID,
			Price:       100,
		}

		customerClient := fixtures.HTTP.NewClient(t.T(), userAuth)
		customerClient.POST(fixtures.Product.URI).
			WithJSON(body).
			Expect().
			Status(http.StatusForbidden)
	})
}

func (t *TestSuite) Test_ProductIntegration_GetByID() {
	t.Run("should be able to get by id", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)
		tenantAuth := fixtures.Auth.TenantOwnerAuth(t.T(), tenant.ID, tenant.UserID)
		productID := fixtures.Product.Create(t.T(), nil, tenantAuth)

		found, status := fixtures.Product.GetByID(t.T(), productID)

		t.Equal(http.StatusOK, status)
		t.Equal(productID, found.ID)
		t.Equal("Name", found.Name)
		t.Equal("Description", found.Description)
	})

	t.Run("should return NotFound when get by id not found", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)
		userAuth := fixtures.Auth.UserAuth(t.T(), tenant.ID, tenant.UserID)
		tenantAuth := fixtures.Auth.TenantOwnerAuth(t.T(), tenant.ID, tenant.UserID)
		_ = fixtures.Product.Create(t.T(), nil, tenantAuth)

		customerClient := fixtures.HTTP.NewClient(t.T(), userAuth)
		customerClient.GET(fixtures.Product.URI + uuid.New().String()).
			Expect().
			Status(http.StatusNotFound).
			Body().NotEmpty()
	})
}

type catalogResponse struct {
	Products   []product_gateway.ListOutput `json:"products"`
	Categories []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"categories"`
}

func (t *TestSuite) Test_ProductIntegration_Catalog() {
	t.Run("should return active products with categories", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)
		tenantAuth := fixtures.Auth.TenantOwnerAuth(t.T(), tenant.ID, tenant.UserID)

		for range 3 {
			fixtures.Product.Create(t.T(), nil, tenantAuth)
		}

		response := new(catalogResponse)
		visitorClient := fixtures.HTTP.NewClient(t.T(), fixtures.RequestContext{TenantID: tenantAuth.TenantID})
		visitorClient.GET(fixtures.Product.URI + "catalog").
			Expect().
			Status(http.StatusOK).
			JSON().Decode(&response)

		t.Len(response.Products, 3)
		for i := range 3 {
			t.NotEmpty(response.Products[i].ID)
		}
	})

	t.Run("should not return products from another tenant", func() {
		anotherTenant := fixtures.Tenant.Create(t.T(), nil)
		anotherTenantAuth := fixtures.Auth.TenantOwnerAuth(t.T(), anotherTenant.ID, anotherTenant.UserID)

		for range 3 {
			fixtures.Product.Create(t.T(), nil, anotherTenantAuth)
		}

		tenant := fixtures.Tenant.Create(t.T(), nil)

		response := new(catalogResponse)
		visitorClient := fixtures.HTTP.NewClient(t.T(), fixtures.RequestContext{TenantID: tenant.ID})
		visitorClient.GET(fixtures.Product.URI + "catalog").
			Expect().
			Status(http.StatusOK).
			JSON().Decode(&response)

		t.Empty(response.Products)
	})
}

func (t *TestSuite) Test_ProductIntegration_Patch() {
	t.Run("should be able to patch", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)
		tenantAuth := fixtures.Auth.TenantOwnerAuth(t.T(), tenant.ID, tenant.UserID)
		productID := fixtures.Product.Create(t.T(), nil, tenantAuth)

		body := product_gateway.PatchValues{
			Name:        new("Updated Name"),
			Description: new("Updated Description"),
		}

		ownerClient := fixtures.HTTP.NewClient(t.T(), fixtures.RequestContext{Token: tenantAuth.Token})
		ownerClient.PATCH(fixtures.Product.URI + productID).
			WithJSON(body).
			Expect().
			Status(http.StatusOK).
			Body().NotEmpty()

		found, status := fixtures.Product.GetByID(t.T(), productID)

		t.Equal(http.StatusOK, status)
		t.Equal(productID, found.ID)
		t.Equal("Updated Name", found.Name)
		t.Equal("Updated Description", found.Description)
	})

	t.Run("should not be able to patch a product from another tenant", func() {
		anotherTenant := fixtures.Tenant.Create(t.T(), nil)
		anotherTenantAuth := fixtures.Auth.TenantOwnerAuth(t.T(), anotherTenant.ID, anotherTenant.UserID)
		anotherProductID := fixtures.Product.Create(t.T(), nil, anotherTenantAuth)

		tenant := fixtures.Tenant.Create(t.T(), nil)
		tenantAuth := fixtures.Auth.TenantOwnerAuth(t.T(), tenant.ID, tenant.UserID)

		body := product_gateway.PatchValues{
			Name:        new("Updated Name"),
			Description: new("Updated Description"),
		}

		ownerClient := fixtures.HTTP.NewClient(t.T(), fixtures.RequestContext{Token: tenantAuth.Token})
		ownerClient.PATCH(fixtures.Product.URI + anotherProductID).
			WithJSON(body).
			Expect().
			Status(http.StatusNotFound).
			Body().NotEmpty()
	})

	t.Run("should not be able to patch as a regular user", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)
		userAuth := fixtures.Auth.UserAuth(t.T(), tenant.ID, tenant.UserID)
		tenantAuth := fixtures.Auth.TenantOwnerAuth(t.T(), tenant.ID, tenant.UserID)
		productID := fixtures.Product.Create(t.T(), nil, tenantAuth)

		body := product_gateway.PatchValues{
			Name: new("Updated Name"),
		}

		customerClient := fixtures.HTTP.NewClient(t.T(), userAuth)
		customerClient.PATCH(fixtures.Product.URI + productID).
			WithJSON(body).
			Expect().
			Status(http.StatusForbidden)
	})
}

// A product's category can only be set to one of the tenant's categories.
func (t *TestSuite) Test_ProductIntegration_PatchCategory() {
	patch := func(auth fixtures.RequestContext, productID string, body any) *httpexpect.Response {
		return fixtures.HTTP.NewClient(t.T(), fixtures.RequestContext{Token: auth.Token}).
			PATCH(fixtures.Product.URI + productID).
			WithJSON(body).
			Expect()
	}

	t.Run("should move the product to another category of the tenant", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)
		tenantAuth := fixtures.Auth.TenantOwnerAuth(t.T(), tenant.ID, tenant.UserID)
		productID := fixtures.Product.Create(t.T(), nil, tenantAuth)
		categoryID := fixtures.Category.Create(t.T(), nil, tenantAuth)

		patch(tenantAuth, productID, product_gateway.PatchValues{CategoryID: new(categoryID)}).
			Status(http.StatusOK)

		found, _ := fixtures.Product.GetByID(t.T(), productID)
		t.Equal(categoryID, found.CategoryID)
	})

	t.Run("should reject an empty category", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)
		tenantAuth := fixtures.Auth.TenantOwnerAuth(t.T(), tenant.ID, tenant.UserID)
		productID := fixtures.Product.Create(t.T(), nil, tenantAuth)
		before, _ := fixtures.Product.GetByID(t.T(), productID)

		patch(tenantAuth, productID, map[string]any{"categoryId": ""}).
			Status(http.StatusBadRequest)

		after, _ := fixtures.Product.GetByID(t.T(), productID)
		t.Equal(before.CategoryID, after.CategoryID)
	})

	t.Run("should not move the product to another tenant's category", func() {
		anotherTenant := fixtures.Tenant.Create(t.T(), nil)
		anotherTenantAuth := fixtures.Auth.TenantOwnerAuth(t.T(), anotherTenant.ID, anotherTenant.UserID)
		anotherCategoryID := fixtures.Category.Create(t.T(), nil, anotherTenantAuth)

		tenant := fixtures.Tenant.Create(t.T(), nil)
		tenantAuth := fixtures.Auth.TenantOwnerAuth(t.T(), tenant.ID, tenant.UserID)
		productID := fixtures.Product.Create(t.T(), nil, tenantAuth)

		patch(tenantAuth, productID, product_gateway.PatchValues{CategoryID: new(anotherCategoryID)}).
			Status(errs.ErrProductPatchFailed.Status).
			JSON().Object().HasValue("code", errs.ErrProductPatchFailed.Code)
	})
}

func (t *TestSuite) Test_ProductIntegration_BackofficePaginate() {
	t.Run("should see products from all tenants", func() {
		tenant1 := fixtures.Tenant.Create(t.T(), nil)
		tenantAuth1 := fixtures.Auth.TenantOwnerAuth(t.T(), tenant1.ID, tenant1.UserID)
		tenant2 := fixtures.Tenant.Create(t.T(), nil)
		tenantAuth2 := fixtures.Auth.TenantOwnerAuth(t.T(), tenant2.ID, tenant2.UserID)

		for range 3 {
			fixtures.Product.Create(t.T(), nil, tenantAuth1)
		}
		for range 3 {
			fixtures.Product.Create(t.T(), nil, tenantAuth2)
		}

		backofficeToken := fixtures.Auth.BackofficeToken(t.T(), tenant1.UserID)

		response := new(product_gateway.PaginateOutput)
		backofficeClient := fixtures.HTTP.NewClient(t.T(), fixtures.RequestContext{Token: backofficeToken})
		backofficeClient.GET(fixtures.Product.BackofficeURI).
			WithQueryObject(database.PaginateInput{Page: 0, PageSize: 10}).
			Expect().
			Status(http.StatusOK).
			JSON().Decode(&response)

		t.Len(response.Data, 6)
	})

	t.Run("should filter by tenantId when provided", func() {
		tenant1 := fixtures.Tenant.Create(t.T(), nil)
		tenantAuth1 := fixtures.Auth.TenantOwnerAuth(t.T(), tenant1.ID, tenant1.UserID)
		tenant2 := fixtures.Tenant.Create(t.T(), nil)
		tenantAuth2 := fixtures.Auth.TenantOwnerAuth(t.T(), tenant2.ID, tenant2.UserID)

		for range 3 {
			fixtures.Product.Create(t.T(), nil, tenantAuth1)
		}
		for range 2 {
			fixtures.Product.Create(t.T(), nil, tenantAuth2)
		}

		backofficeToken := fixtures.Auth.BackofficeToken(t.T(), tenant1.UserID)

		response := new(product_gateway.PaginateOutput)
		backofficeClient := fixtures.HTTP.NewClient(t.T(), fixtures.RequestContext{Token: backofficeToken})
		backofficeClient.GET(fixtures.Product.BackofficeURI).
			WithQueryObject(map[string]any{
				"Page":     0,
				"PageSize": 10,
				"tenantId": tenant1.ID,
			}).
			Expect().
			Status(http.StatusOK).
			JSON().Decode(&response)

		t.Len(response.Data, 3)
	})
}

func (t *TestSuite) Test_ProductIntegration_Delete() {
	t.Run("should be able to delete", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)
		userAuth := fixtures.Auth.UserAuth(t.T(), tenant.ID, tenant.UserID)
		tenantAuth := fixtures.Auth.TenantOwnerAuth(t.T(), tenant.ID, tenant.UserID)
		productID := fixtures.Product.Create(t.T(), nil, tenantAuth)

		ownerClient := fixtures.HTTP.NewClient(t.T(), fixtures.RequestContext{Token: tenantAuth.Token})
		ownerClient.DELETE(fixtures.Product.URI + productID).
			Expect().
			Status(http.StatusNoContent)

		customerClient := fixtures.HTTP.NewClient(t.T(), userAuth)
		customerClient.GET(fixtures.Product.URI + productID).
			Expect().
			Status(http.StatusNotFound)
	})

	t.Run("should not be able to delete a product from another tenant", func() {
		anotherTenant := fixtures.Tenant.Create(t.T(), nil)
		anotherTenantAuth := fixtures.Auth.TenantOwnerAuth(t.T(), anotherTenant.ID, anotherTenant.UserID)
		anotherProductID := fixtures.Product.Create(t.T(), nil, anotherTenantAuth)

		tenant := fixtures.Tenant.Create(t.T(), nil)
		tenantAuth := fixtures.Auth.TenantOwnerAuth(t.T(), tenant.ID, tenant.UserID)

		ownerClient := fixtures.HTTP.NewClient(t.T(), fixtures.RequestContext{Token: tenantAuth.Token})
		ownerClient.DELETE(fixtures.Product.URI + anotherProductID).
			Expect().
			Status(http.StatusNotFound).
			Body().NotEmpty()
	})

	t.Run("should not be able to delete as a regular user", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)
		userAuth := fixtures.Auth.UserAuth(t.T(), tenant.ID, tenant.UserID)
		tenantAuth := fixtures.Auth.TenantOwnerAuth(t.T(), tenant.ID, tenant.UserID)
		productID := fixtures.Product.Create(t.T(), nil, tenantAuth)

		customerClient := fixtures.HTTP.NewClient(t.T(), userAuth)
		customerClient.DELETE(fixtures.Product.URI + productID).
			Expect().
			Status(http.StatusForbidden)
	})
}
