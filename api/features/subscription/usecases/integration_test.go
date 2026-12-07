package usecases_test

import (
	"net/http"
	"testing"

	"github.com/Rabi-IT/rabi-food-core/domain/payment_status"
	"github.com/Rabi-IT/rabi-food-core/features/subscription"
	g "github.com/Rabi-IT/rabi-food-core/features/subscription/gateway"
	"github.com/Rabi-IT/rabi-food-core/features/subscription/usecases"
	"github.com/Rabi-IT/rabi-food-core/fixtures"
	"github.com/Rabi-IT/rabi-food-core/libs/errs"
	"github.com/Rabi-IT/rabi-food-core/libs/http/middlewares"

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

func (t *TestSuite) Test_SubscriptionIntegration_Create() {
	t.Run("should be able to create", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)
		userAuth := fixtures.Auth.UserAuth(t.T(), tenant.ID, tenant.UserID)
		tenantAuth := fixtures.Auth.TenantOwnerAuth(t.T(), tenant.ID, tenant.UserID)
		fixtures.Subscription.UpsertConfig(t.T(), nil, tenantAuth)

		Body := &usecases.CreateInput{
			CheckoutKey: uuid.Must(uuid.NewV7()).String(),
			Items: []usecases.SubscriptionItemInput{
				{
					ProductID: fixtures.Product.Create(t.T(), nil, tenantAuth),
					Quantity:  1,
				},
			},
			DeliveryDays: []g.DeliveryDay{
				{
					Weekday:   0,
					StartHour: 10,
					EndHour:   12,
				},
			},
			TotalCycles: 10,
			Notes:       "Notes",
		}

		var ids []string
		customerClient := fixtures.HTTP.NewClient(t.T(), userAuth)
		customerClient.POST(fixtures.Subscription.URI).
			WithJSON(Body).
			Expect().
			Status(http.StatusCreated).
			JSON().Decode(&ids)

		t.NotEmpty(ids)
	})

	t.Run("should fail if required fields are empty", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)
		userAuth := fixtures.Auth.UserAuth(t.T(), tenant.ID, tenant.UserID)
		tenantAuth := fixtures.Auth.TenantOwnerAuth(t.T(), tenant.ID, tenant.UserID)
		fixtures.Subscription.UpsertConfig(t.T(), nil, tenantAuth)

		Body := map[string]any{
			"autoRenew": false,
			"notes":     "",
		}

		response := new(middlewares.ValidationErrorResponse)
		customerClient := fixtures.HTTP.NewClient(t.T(), userAuth)
		customerClient.POST(fixtures.Subscription.URI).
			WithJSON(Body).
			Expect().
			Status(http.StatusBadRequest).
			JSON().Decode(&response)

		t.Len(response.Errors, 4)
		requiredFields := []string{"items", "deliveryDays", "totalCycles", "checkoutKey"}
		for i := range response.Errors {
			t.Contains(requiredFields, response.Errors[i].Field)
			t.Equal("required", response.Errors[i].Tag)
		}
	})

	t.Run("should not fail if optional fields are empty", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)
		userAuth := fixtures.Auth.UserAuth(t.T(), tenant.ID, tenant.UserID)
		tenantAuth := fixtures.Auth.TenantOwnerAuth(t.T(), tenant.ID, tenant.UserID)
		fixtures.Subscription.UpsertConfig(t.T(), nil, tenantAuth)

		Body := map[string]any{
			"checkoutKey": uuid.Must(uuid.NewV7()).String(),
			"items": []usecases.SubscriptionItemInput{
				{
					ProductID: fixtures.Product.Create(t.T(), nil, tenantAuth),
					Quantity:  1,
				},
			},
			"deliveryDays": []g.DeliveryDay{
				{
					Weekday:   0,
					StartHour: 10,
					EndHour:   12,
				},
			},
			"totalCycles": 10,
		}

		customerClient := fixtures.HTTP.NewClient(t.T(), userAuth)
		customerClient.POST(fixtures.Subscription.URI).
			WithJSON(Body).
			Expect().
			Status(http.StatusCreated).
			Body().NotEmpty()
	})

	t.Run("should return 400 INVALID_BODY for a malformed body", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)
		userAuth := fixtures.Auth.UserAuth(t.T(), tenant.ID, tenant.UserID)

		customerClient := fixtures.HTTP.NewClient(t.T(), userAuth)
		customerClient.POST(fixtures.Subscription.URI).
			WithHeader("Content-Type", "application/json").
			WithText("{not json").
			Expect().
			Status(http.StatusBadRequest).
			JSON().Object().HasValue("code", errs.ErrInvalidBody.Code)
	})
}

func (t *TestSuite) Test_SubscriptionIntegration_GetByID() {
	t.Run("should be able to get by id", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)
		userAuth := fixtures.Auth.UserAuth(t.T(), tenant.ID, tenant.UserID)
		tenantAuth := fixtures.Auth.TenantOwnerAuth(t.T(), tenant.ID, tenant.UserID)
		fixtures.Subscription.UpsertConfig(t.T(), nil, tenantAuth)
		subscriptionID := fixtures.Subscription.Create(t.T(), nil, tenantAuth)

		response := new(g.GetByIDOutput)
		customerClient := fixtures.HTTP.NewClient(t.T(), userAuth)
		customerClient.GET(fixtures.Subscription.URI + subscriptionID).
			Expect().
			Status(http.StatusOK).
			JSON().Decode(&response)

		t.Equal(subscriptionID, response.ID)
		t.Equal(tenant.ID, response.TenantID)
		t.Equal(tenant.UserID, response.UserID)
		t.Equal(subscription.StatusActive, response.Status)

		t.Len(response.DeliveryDays, 1)
		deliveryDay := response.DeliveryDays[0]
		t.Equal(fixtures.Subscription.DEFAULT_DELIVERY_WEEKDAY, deliveryDay.Weekday)
		t.Equal(fixtures.Subscription.DEFAULT_DELIVERY_START_HOUR, deliveryDay.StartHour)
		t.Equal(fixtures.Subscription.DEFAULT_DELIVERY_END_HOUR, deliveryDay.EndHour)

		t.NotEmpty(response.ProductID)
		t.Equal(fixtures.Subscription.DEFAULT_NOTES, response.Notes)
		t.Equal(fixtures.Subscription.DEFAULT_TOTAL_CYCLES, response.TotalCycles)
		t.Equal(fixtures.Subscription.DEFAULT_TOTAL_CYCLES, response.RemainingCycles)
		t.EqualValues(0, response.CycleDiscount)
		t.Equal(fixtures.Subscription.DEFAULT_CUTOFF_OFFSET_MINUTES, response.CutoffOffsetMinutes)
		t.True(response.AutoRenew)
	})

	t.Run("should return NotFound when get by id not found", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)
		userAuth := fixtures.Auth.UserAuth(t.T(), tenant.ID, tenant.UserID)
		tenantAuth := fixtures.Auth.TenantOwnerAuth(t.T(), tenant.ID, tenant.UserID)
		fixtures.Subscription.UpsertConfig(t.T(), nil, tenantAuth)
		fixtures.Subscription.Create(t.T(), nil, tenantAuth)

		customerClient := fixtures.HTTP.NewClient(t.T(), userAuth)
		customerClient.GET(fixtures.Subscription.URI + uuid.New().String()).
			Expect().
			Status(http.StatusNotFound).
			Body().NotEmpty()
	})
}

func (t *TestSuite) Test_SubscriptionIntegration_Paginate() {
	t.Run("should paginate own subscriptions", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)
		userAuth := fixtures.Auth.UserAuth(t.T(), tenant.ID, tenant.UserID)
		tenantAuth := fixtures.Auth.TenantOwnerAuth(t.T(), tenant.ID, tenant.UserID)
		fixtures.Subscription.UpsertConfig(t.T(), nil, tenantAuth)

		for range 3 {
			fixtures.Subscription.Create(t.T(), nil, tenantAuth)
		}

		response := new(g.PaginateOutput)
		customerClient := fixtures.HTTP.NewClient(t.T(), userAuth)
		customerClient.GET(fixtures.Subscription.URI).
			WithQueryObject(map[string]any{"Page": 0, "PageSize": 10}).
			Expect().
			Status(http.StatusOK).
			JSON().Decode(&response)

		t.Len(response.Data, 3)
	})

	t.Run("should not see subscriptions from another tenant", func() {
		anotherTenant := fixtures.Tenant.Create(t.T(), nil)
		anotherTenantAuth := fixtures.Auth.TenantOwnerAuth(t.T(), anotherTenant.ID, anotherTenant.UserID)
		fixtures.Subscription.UpsertConfig(t.T(), nil, anotherTenantAuth)

		for range 3 {
			fixtures.Subscription.Create(t.T(), nil, anotherTenantAuth)
		}

		tenant := fixtures.Tenant.Create(t.T(), nil)
		userAuth := fixtures.Auth.UserAuth(t.T(), tenant.ID, tenant.UserID)

		response := new(g.PaginateOutput)
		customerClient := fixtures.HTTP.NewClient(t.T(), userAuth)
		customerClient.GET(fixtures.Subscription.URI).
			WithQueryObject(map[string]any{"Page": 0, "PageSize": 10}).
			Expect().
			Status(http.StatusOK).
			JSON().Decode(&response)

		t.Empty(response.Data)
	})

	// Customers may use any tenant through X-Tenant-ID, so the header alone must never expose
	// other customers' subscriptions.
	t.Run("should not see other customers' subscriptions when using their tenant header", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)
		tenantAuth := fixtures.Auth.TenantOwnerAuth(t.T(), tenant.ID, tenant.UserID)
		fixtures.Subscription.UpsertConfig(t.T(), nil, tenantAuth)
		fixtures.Subscription.Create(t.T(), nil, tenantAuth)

		stranger := fixtures.Auth.UserAuth(t.T(), tenant.ID, "")

		response := new(g.PaginateOutput)
		strangerClient := fixtures.HTTP.NewClient(t.T(), stranger)
		strangerClient.GET(fixtures.Subscription.URI).
			WithQueryObject(map[string]any{"Page": 0, "PageSize": 10}).
			Expect().
			Status(http.StatusOK).
			JSON().Decode(&response)

		t.Empty(response.Data)
	})

	t.Run("should let the tenant owner see the subscriptions of every customer", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)
		tenantAuth := fixtures.Auth.TenantOwnerAuth(t.T(), tenant.ID, tenant.UserID)
		fixtures.Subscription.UpsertConfig(t.T(), nil, tenantAuth)
		customer := fixtures.Auth.UserAuth(t.T(), tenant.ID, "")
		subscriptionID := fixtures.Subscription.Create(t.T(), nil, customer)

		response := new(g.PaginateOutput)
		ownerClient := fixtures.HTTP.NewClient(t.T(), tenantAuth)
		ownerClient.GET(fixtures.Subscription.URI).
			WithQueryObject(map[string]any{"Page": 0, "PageSize": 10}).
			Expect().
			Status(http.StatusOK).
			JSON().Decode(&response)

		t.Require().Len(response.Data, 1)
		t.Equal(subscriptionID, response.Data[0].ID)
	})

	// Without the scoped token an owner is a customer like any other, free to shop in other
	// tenants through X-Tenant-ID: the route must not confine them to the tenant they own.
	t.Run("should let an owner signed in as a customer see their own subscriptions in another tenant", func() {
		ownTenant := fixtures.Tenant.Create(t.T(), nil)
		fixtures.Subscription.UpsertConfig(t.T(), nil, fixtures.Auth.TenantOwnerAuth(t.T(), ownTenant.ID, ownTenant.UserID))
		fixtures.Subscription.Create(t.T(), nil, fixtures.Auth.UserAuth(t.T(), ownTenant.ID, ""))
		fixtures.Subscription.Create(t.T(), nil, fixtures.Auth.UserAuth(t.T(), ownTenant.ID, ownTenant.UserID))

		otherTenant := fixtures.Tenant.Create(t.T(), nil)
		fixtures.Subscription.UpsertConfig(t.T(), nil, fixtures.Auth.TenantOwnerAuth(t.T(), otherTenant.ID, otherTenant.UserID))
		ownerAsCustomer := fixtures.Auth.UserAuth(t.T(), otherTenant.ID, ownTenant.UserID)
		subscriptionID := fixtures.Subscription.Create(t.T(), nil, ownerAsCustomer)

		response := new(g.PaginateOutput)
		ownerAsCustomerClient := fixtures.HTTP.NewClient(t.T(), ownerAsCustomer)
		ownerAsCustomerClient.GET(fixtures.Subscription.URI).
			WithQueryObject(map[string]any{"Page": 0, "PageSize": 10}).
			Expect().
			Status(http.StatusOK).
			JSON().Decode(&response)

		t.Require().Len(response.Data, 1)
		t.Equal(subscriptionID, response.Data[0].ID)
	})
}

func (t *TestSuite) Test_SubscriptionIntegration_UpsertConfig() {
	t.Run("should let the tenant owner update the config", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)
		tenantAuth := fixtures.Auth.TenantOwnerAuth(t.T(), tenant.ID, tenant.UserID)

		fixtures.Subscription.UpsertConfig(t.T(), nil, tenantAuth)

		config := fixtures.Subscription.GetConfig(t.T(), tenant.ID)
		t.Equal(fixtures.Subscription.DEFAULT_MAX_ATTEMPTS_PER_ORDER, config.MaxAttemptsPerOrder)
		t.Equal(fixtures.Subscription.DEFAULT_CUTOFF_OFFSET_MINUTES, config.CutoffOffsetMinutes)
		t.Len(config.DiscountRules, 1)
	})

	t.Run("should not let a customer change the config of a tenant", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)
		tenantAuth := fixtures.Auth.TenantOwnerAuth(t.T(), tenant.ID, tenant.UserID)
		fixtures.Subscription.UpsertConfig(t.T(), nil, tenantAuth)
		before := fixtures.Subscription.GetConfig(t.T(), tenant.ID)

		stranger := fixtures.Auth.UserAuth(t.T(), tenant.ID, "")

		err := new(errs.ApiError)
		strangerClient := fixtures.HTTP.NewClient(t.T(), stranger)
		strangerClient.PUT(fixtures.Subscription.URI + "config").
			WithJSON(g.UpsertConfigInput{MaxAttemptsPerOrder: 1, CutoffOffsetMinutes: 1, OrderLeadMinutes: 1}).
			Expect().
			Status(http.StatusForbidden).
			JSON().Decode(err)

		t.Equal(errs.ErrForbidden.Code, err.Code)
		t.Equal(before, fixtures.Subscription.GetConfig(t.T(), tenant.ID))
	})

	t.Run("should take the tenant from the token, with no X-Tenant-ID header", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)
		tenantAuth := fixtures.Auth.TenantOwnerAuth(t.T(), tenant.ID, tenant.UserID)

		ownerClient := fixtures.HTTP.NewClient(t.T(), fixtures.RequestContext{Token: tenantAuth.Token})
		ownerClient.PUT(fixtures.Subscription.URI + "config").
			WithJSON(g.UpsertConfigInput{MaxAttemptsPerOrder: 2, CutoffOffsetMinutes: 1, OrderLeadMinutes: 1}).
			Expect().
			Status(http.StatusOK)

		t.EqualValues(2, fixtures.Subscription.GetConfig(t.T(), tenant.ID).MaxAttemptsPerOrder)
	})

	t.Run("should apply the config to the tenant of the token, ignoring the header", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)
		tenantAuth := fixtures.Auth.TenantOwnerAuth(t.T(), tenant.ID, tenant.UserID)

		victim := fixtures.Tenant.Create(t.T(), nil)
		victimAuth := fixtures.Auth.TenantOwnerAuth(t.T(), victim.ID, victim.UserID)
		fixtures.Subscription.UpsertConfig(t.T(), nil, victimAuth)
		before := fixtures.Subscription.GetConfig(t.T(), victim.ID)

		fixtures.Subscription.UpsertConfig(t.T(), &g.UpsertConfigInput{
			MaxAttemptsPerOrder: 1,
			CutoffOffsetMinutes: 1,
			OrderLeadMinutes:    1,
		}, fixtures.RequestContext{Token: tenantAuth.Token, TenantID: victim.ID})

		t.Equal(before, fixtures.Subscription.GetConfig(t.T(), victim.ID))
		t.EqualValues(1, fixtures.Subscription.GetConfig(t.T(), tenant.ID).MaxAttemptsPerOrder)
	})
}

// The payment provider confirms a subscription's payment by webhook. It sends no tenant: the subscription
// identifies it.
func (t *TestSuite) Test_SubscriptionIntegration_PaymentReceived() {
	t.Run("should mark the subscription paid when the provider's webhook arrives", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)
		tenantAuth := fixtures.Auth.TenantOwnerAuth(t.T(), tenant.ID, tenant.UserID)
		fixtures.Subscription.UpsertConfig(t.T(), nil, tenantAuth)
		userAuth := fixtures.Auth.UserAuth(t.T(), tenant.ID, "")
		subscriptionID := fixtures.Subscription.Create(t.T(), nil, userAuth)
		before, _ := fixtures.Subscription.GetByID(t.T(), subscriptionID, userAuth)
		t.Equal(payment_status.StatusPending, before.PaymentStatus)

		status := fixtures.Subscription.PaymentReceived(t.T(), subscriptionID, before.PaymentAmount)

		t.Equal(http.StatusOK, status)
		after, _ := fixtures.Subscription.GetByID(t.T(), subscriptionID, userAuth)
		t.Equal(payment_status.StatusPaid, after.PaymentStatus)
	})

	t.Run("should reject a webhook not signed with the webhook secret", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)
		tenantAuth := fixtures.Auth.TenantOwnerAuth(t.T(), tenant.ID, tenant.UserID)
		fixtures.Subscription.UpsertConfig(t.T(), nil, tenantAuth)
		userAuth := fixtures.Auth.UserAuth(t.T(), tenant.ID, "")
		subscriptionID := fixtures.Subscription.Create(t.T(), nil, userAuth)
		before, _ := fixtures.Subscription.GetByID(t.T(), subscriptionID, userAuth)

		status := fixtures.Subscription.PaymentReceivedSignedWith(t.T(), subscriptionID, before.PaymentAmount, "whsec_forged")

		t.Equal(errs.ErrInvalidWebhookSignature.Status, status)
		after, _ := fixtures.Subscription.GetByID(t.T(), subscriptionID, userAuth)
		t.Equal(payment_status.StatusPending, after.PaymentStatus)
	})
}

func (t *TestSuite) Test_SubscriptionIntegration_BackofficePaginate() {
	t.Run("should see subscriptions from all tenants", func() {
		tenant1 := fixtures.Tenant.Create(t.T(), nil)
		tenantAuth1 := fixtures.Auth.TenantOwnerAuth(t.T(), tenant1.ID, tenant1.UserID)
		fixtures.Subscription.UpsertConfig(t.T(), nil, tenantAuth1)

		tenant2 := fixtures.Tenant.Create(t.T(), nil)
		tenantAuth2 := fixtures.Auth.TenantOwnerAuth(t.T(), tenant2.ID, tenant2.UserID)
		fixtures.Subscription.UpsertConfig(t.T(), nil, tenantAuth2)

		for range 2 {
			fixtures.Subscription.Create(t.T(), nil, tenantAuth1)
		}
		for range 2 {
			fixtures.Subscription.Create(t.T(), nil, tenantAuth2)
		}

		backofficeToken := fixtures.Auth.BackofficeToken(t.T(), tenant1.UserID)

		response := new(g.PaginateOutput)
		backofficeClient := fixtures.HTTP.NewClient(t.T(), fixtures.RequestContext{Token: backofficeToken})
		backofficeClient.GET(fixtures.Subscription.BackofficeURI).
			WithQueryObject(map[string]any{"Page": 0, "PageSize": 10}).
			Expect().
			Status(http.StatusOK).
			JSON().Decode(&response)

		t.Len(response.Data, 4)
	})

	t.Run("should filter by tenantId when provided", func() {
		tenant1 := fixtures.Tenant.Create(t.T(), nil)
		tenantAuth1 := fixtures.Auth.TenantOwnerAuth(t.T(), tenant1.ID, tenant1.UserID)
		fixtures.Subscription.UpsertConfig(t.T(), nil, tenantAuth1)

		tenant2 := fixtures.Tenant.Create(t.T(), nil)
		tenantAuth2 := fixtures.Auth.TenantOwnerAuth(t.T(), tenant2.ID, tenant2.UserID)
		fixtures.Subscription.UpsertConfig(t.T(), nil, tenantAuth2)

		for range 2 {
			fixtures.Subscription.Create(t.T(), nil, tenantAuth1)
		}
		fixtures.Subscription.Create(t.T(), nil, tenantAuth2)

		backofficeToken := fixtures.Auth.BackofficeToken(t.T(), tenant1.UserID)

		response := new(g.PaginateOutput)
		backofficeClient := fixtures.HTTP.NewClient(t.T(), fixtures.RequestContext{Token: backofficeToken})
		backofficeClient.GET(fixtures.Subscription.BackofficeURI).
			WithQueryObject(map[string]any{
				"Page":     0,
				"PageSize": 10,
				"tenantId": tenant1.ID,
			}).
			Expect().
			Status(http.StatusOK).
			JSON().Decode(&response)

		t.Len(response.Data, 2)
	})
}

func (t *TestSuite) Test_SubscriptionIntegration_Delete() {
	t.Run("should not be able to delete", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)
		userAuth := fixtures.Auth.UserAuth(t.T(), tenant.ID, tenant.UserID)
		tenantAuth := fixtures.Auth.TenantOwnerAuth(t.T(), tenant.ID, tenant.UserID)
		fixtures.Subscription.UpsertConfig(t.T(), nil, tenantAuth)
		subscriptionID := fixtures.Subscription.Create(t.T(), nil, tenantAuth)

		customerClient := fixtures.HTTP.NewClient(t.T(), userAuth)
		customerClient.DELETE(fixtures.Subscription.URI + subscriptionID).
			Expect().
			Status(http.StatusMethodNotAllowed)
	})
}

func (t *TestSuite) Test_SubscriptionIntegration_Checkout() {
	t.Run("should create one subscription with every product, charged once", func() {
		t.T().Skip("Pending: one subscription per checkout")
	})

	t.Run("should store each product's unit price and discounts as sold, unchanged by later catalog changes", func() {
		t.T().Skip("Pending: one subscription per checkout")
	})

	t.Run("should return the existing subscription when the same checkout key is retried", func() {
		t.T().Skip("Pending: one subscription per checkout")
	})

	t.Run("should answer 409 when another user sends an existing checkout key", func() {
		t.T().Skip("Pending: one subscription per checkout")
	})

	t.Run("should reject a checkout key that is not a UUIDv7 or whose time is out of tolerance", func() {
		t.T().Skip("Pending: one subscription per checkout")
	})
}

func (t *TestSuite) Test_SubscriptionIntegration_CancelItem() {
	t.Run("should keep the subscription active with the remaining products", func() {
		t.T().Skip("Pending: cancel one product")
	})

	t.Run("should record who cancelled the product, customer or tenant, and when in the history", func() {
		t.T().Skip("Pending: cancel one product")
	})

	t.Run("should take the product out of deliveries whose cutoff has not passed", func() {
		t.T().Skip("Pending: cancel one product")
	})

	t.Run("should keep the product in deliveries whose cutoff has passed", func() {
		t.T().Skip("Pending: cancel one product")
	})

	t.Run("should let only the subscription's customer or its tenant cancel a product", func() {
		t.T().Skip("Pending: cancel one product")
	})
}

func (t *TestSuite) Test_SubscriptionIntegration_ChangeItems() {
	t.Run("should swap a product with no extra charge, turning the old one's credit into deliveries of the new one at its current price", func() {
		t.T().Skip("Pending: change products and schedule")
	})

	t.Run("should apply a change from the first delivery whose cutoff has not passed", func() {
		t.T().Skip("Pending: change products and schedule")
	})

	t.Run("should change the schedule without changing how many deliveries were paid", func() {
		t.T().Skip("Pending: change products and schedule")
	})
}

func (t *TestSuite) Test_SubscriptionIntegration_Extension() {
	t.Run("should compute a cancelled product's credit from its net value as sold, discounts included, times the undelivered cycles", func() {
		t.T().Skip("Pending: credit and extension")
	})

	t.Run("should extend the remaining products with the credit instead of refunding it", func() {
		t.T().Skip("Pending: credit and extension")
	})

	t.Run("should round up to one more delivery when the missing amount is within the tenant's tolerance", func() {
		t.T().Skip("Pending: credit and extension")
	})

	t.Run("should show the amount lost and ask for confirmation when it cannot round up", func() {
		t.T().Skip("Pending: credit and extension")
	})

	t.Run("should offer another product to absorb the leftover, never with more deliveries than remain", func() {
		t.T().Skip("Pending: credit and extension")
	})
}

func (t *TestSuite) Test_SubscriptionIntegration_Refund() {
	t.Run("should refund only the cancelled product's net value of the undelivered cycles", func() {
		t.T().Skip("Pending: partial refund of the single charge")
	})

	t.Run("should let the customer get the money back within 7 days of the first delivery", func() {
		t.T().Skip("Pending: partial refund of the single charge")
	})

	t.Run("should let the customer get the money back after 7 days as the last step, after the alternatives", func() {
		t.T().Skip("Pending: partial refund of the single charge")
	})

	t.Run("should let the customer choose refund, swap or extension when the tenant cancels a product", func() {
		t.T().Skip("Pending: partial refund of the single charge")
	})

	t.Run("should record the refund as pending in the same transaction that cancels the product", func() {
		t.T().Skip("Pending: partial refund of the single charge")
	})

	t.Run("should send each refund to the provider with its own idempotency key, so a retry never refunds twice", func() {
		t.T().Skip("Pending: partial refund of the single charge")
	})

	t.Run("should keep refund_pending while another refund is not confirmed", func() {
		t.T().Skip("Pending: partial refund of the single charge")
	})

	t.Run("should ignore a repeated refund confirmation from the provider, also when two arrive at once", func() {
		t.T().Skip("Pending: partial refund of the single charge")
	})
}

func (t *TestSuite) Test_SubscriptionIntegration_TenantChanges() {
	t.Run("should keep delivering a product taken off sale to its current subscribers", func() {
		t.T().Skip("Pending: tenant changes")
	})
}

func (t *TestSuite) Test_SubscriptionIntegration_Deliveries() {
	t.Run("should record the products of each delivery, so a later change never rewrites a past one", func() {
		t.T().Skip("Pending: deliveries")
	})

	t.Run("should decrement remaining cycles only when a delivery is generated", func() {
		t.T().Skip("Pending: deliveries")
	})

	t.Run("should schedule deliveries in the tenant's timezone", func() {
		t.T().Skip("Pending: deliveries")
	})
}

func (t *TestSuite) Test_SubscriptionIntegration_Pause() {
	t.Run("should pause one product without pausing the others of the checkout", func() {
		t.T().Skip("Pending: pause")
	})

	t.Run("should record pause and resume in the history", func() {
		t.T().Skip("Pending: pause")
	})

	t.Run("should create no deliveries while paused and move the end of the subscription", func() {
		t.T().Skip("Pending: pause")
	})
}

func (t *TestSuite) Test_SubscriptionIntegration_Renewal() {
	t.Run("should renew as a new subscription linked to the previous one, charged once", func() {
		t.T().Skip("Pending: renewal")
	})

	t.Run("should renew when the first product ends, adding cycles to the others up to the same end date", func() {
		t.T().Skip("Pending: renewal")
	})

	t.Run("should renew with the same cycles, charging all of them at once", func() {
		t.T().Skip("Pending: renewal")
	})

	t.Run("should renew with the current catalog prices and discounts", func() {
		t.T().Skip("Pending: renewal")
	})

	t.Run("should notify the customer of a new price before renewing, with the option to cancel", func() {
		t.T().Skip("Pending: renewal")
	})
}
