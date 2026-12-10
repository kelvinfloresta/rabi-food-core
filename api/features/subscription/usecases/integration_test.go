package usecases_test

import (
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/Rabi-IT/rabi-food-core/features/subscription"
	g "github.com/Rabi-IT/rabi-food-core/features/subscription/gateway"
	"github.com/Rabi-IT/rabi-food-core/features/subscription/usecases"
	"github.com/Rabi-IT/rabi-food-core/fixtures"
	"github.com/Rabi-IT/rabi-food-core/libs/errs"
	"github.com/Rabi-IT/rabi-food-core/libs/http/middlewares"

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

const needsStripe = "Pending: needs Stripe's test environment"

func (t *TestSuite) Test_SubscriptionIntegration_Create() {
	t.Run("should be able to create", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)
		userAuth := fixtures.Auth.UserAuth(t.T(), tenant.ID, tenant.UserID)
		tenantAuth := fixtures.Auth.TenantOwnerAuth(t.T(), tenant.ID, tenant.UserID)
		fixtures.Subscription.UpsertConfig(t.T(), nil, tenantAuth)

		Body := &usecases.CreateInput{
			CheckoutKey: uuid.Must(uuid.NewV7()).String(),
			Items: []usecases.CreateItemInput{
				{
					ProductID: fixtures.Product.Create(t.T(), nil, tenantAuth),
					Quantity:  1,
				},
			},
			DeliveryDays: []subscription.DeliveryDay{
				{
					Weekday:   0,
					StartHour: 10,
					EndHour:   12,
				},
			},
			TotalCycles: 10,
			Notes:       "Notes",
		}

		customerClient := fixtures.HTTP.NewClient(t.T(), userAuth)
		id := customerClient.POST(fixtures.Subscription.URI).
			WithJSON(Body).
			Expect().
			Status(http.StatusCreated).
			Body().Raw()

		created, _ := fixtures.Subscription.GetByID(t.T(), id, userAuth)
		t.Equal(subscription.StatusPendingPayment, created.Status)
		t.Positive(created.Amount)
		t.Nil(created.PaidAt)
		t.Equal(Body.Notes, created.Notes)
		t.Require().Len(created.Items, 1)
		t.Equal(Body.Items[0].ProductID, created.Items[0].ProductID)
		t.Equal(Body.DeliveryDays, created.Items[0].DeliveryDays)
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
			"items": []usecases.CreateItemInput{
				{
					ProductID: fixtures.Product.Create(t.T(), nil, tenantAuth),
					Quantity:  1,
				},
			},
			"deliveryDays": []subscription.DeliveryDay{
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

	t.Run("should return 400 DUPLICATE_PRODUCT when a product comes twice", func() {
		p := fixtures.Subscription.NewPurchase(t.T(), &fixtures.PurchaseInput{Unpaid: true})
		p.Body.CheckoutKey = uuid.Must(uuid.NewV7()).String()
		p.Body.Items = append(p.Body.Items, p.Body.Items[0])

		fixtures.HTTP.NewClient(t.T(), p.Customer).POST(fixtures.Subscription.URI).
			WithJSON(p.Body).
			Expect().
			Status(http.StatusBadRequest).
			JSON().Object().HasValue("code", errs.ErrDuplicateProduct.Code)
	})

	t.Run("should return 400 DUPLICATE_DELIVERY_WEEKDAY when a weekday comes twice", func() {
		p := fixtures.Subscription.NewPurchase(t.T(), &fixtures.PurchaseInput{Unpaid: true})
		p.Body.CheckoutKey = uuid.Must(uuid.NewV7()).String()
		p.Body.DeliveryDays = []subscription.DeliveryDay{
			{Weekday: 1, StartHour: 10, EndHour: 12},
			{Weekday: 1, StartHour: 14, EndHour: 16},
		}

		fixtures.HTTP.NewClient(t.T(), p.Customer).POST(fixtures.Subscription.URI).
			WithJSON(p.Body).
			Expect().
			Status(http.StatusBadRequest).
			JSON().Object().HasValue("code", errs.ErrDuplicateDeliveryWeekday.Code)
	})

	t.Run("should return 404 PRODUCT_NOT_FOUND for a product of another tenant or taken off sale", func() {
		other := fixtures.Subscription.NewPurchase(t.T(), &fixtures.PurchaseInput{Unpaid: true})
		p := fixtures.Subscription.NewPurchase(t.T(), &fixtures.PurchaseInput{Unpaid: true})

		p.Body.CheckoutKey = uuid.Must(uuid.NewV7()).String()
		p.Body.Items[0].ProductID = other.ProductIDs[0]
		fixtures.HTTP.NewClient(t.T(), p.Customer).POST(fixtures.Subscription.URI).
			WithJSON(p.Body).
			Expect().
			Status(http.StatusNotFound).
			JSON().Object().HasValue("code", errs.ErrProductNotFound.Code)

		fixtures.HTTP.NewClient(t.T(), p.Owner).DELETE(fixtures.Product.URI + p.ProductIDs[0]).
			Expect().
			StatusRange(httpexpect.Status2xx)
		p.Body.CheckoutKey = uuid.Must(uuid.NewV7()).String()
		p.Body.Items[0].ProductID = p.ProductIDs[0]
		fixtures.HTTP.NewClient(t.T(), p.Customer).POST(fixtures.Subscription.URI).
			WithJSON(p.Body).
			Expect().
			Status(http.StatusNotFound).
			JSON().Object().HasValue("code", errs.ErrProductNotFound.Code)
	})

	t.Run("should refuse a purchase while the tenant has no subscription config", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)
		owner := fixtures.Auth.TenantOwnerAuth(t.T(), tenant.ID, tenant.UserID)
		customer := fixtures.Auth.UserAuth(t.T(), tenant.ID, "")
		productID := fixtures.Product.Create(t.T(), nil, owner)

		fixtures.HTTP.NewClient(t.T(), customer).POST(fixtures.Subscription.URI).
			WithJSON(usecases.CreateInput{
				CheckoutKey:  uuid.Must(uuid.NewV7()).String(),
				Items:        []usecases.CreateItemInput{{ProductID: productID, Quantity: 1}},
				DeliveryDays: fixtures.Subscription.EveryDay(10, 12),
				TotalCycles:  1,
			}).
			Expect().
			Status(errs.ErrTenantSubscriptionNotConfigured.Status).
			JSON().Object().HasValue("code", errs.ErrTenantSubscriptionNotConfigured.Code)
	})

	t.Run("should renew as a new period with the same root and the items copied", func() {
		t.T().Skip("Pending: TODO, renewal job")
	})

	t.Run("should swap a product by closing the subscription as superseded and buying a new one with its credit", func() {
		t.T().Skip("Pending: delivery 8, product swap")
	})

	t.Run("should expire a purchase still unpaid after 15 minutes and cancel its charge", func() {
		t.T().Skip("Pending: delivery 3, expiration of unpaid purchases")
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
		t.Equal(subscription.StatusPendingPayment, response.Status)
		t.Equal(fixtures.Subscription.DEFAULT_NOTES, response.Notes)
		t.Equal(fixtures.Subscription.DEFAULT_CUTOFF_OFFSET_MINUTES, response.CutoffOffsetMinutes)
		t.True(response.AutoRenew)

		t.Require().Len(response.Items, 1)
		item := response.Items[0]
		t.NotEmpty(item.ProductID)
		t.Equal("Name", item.ProductName)
		t.Equal(fixtures.Subscription.DEFAULT_TOTAL_CYCLES, item.TotalCycles)
		t.Equal(fixtures.Subscription.DEFAULT_TOTAL_CYCLES, item.RemainingCycles)
		t.EqualValues(0, item.CycleDiscount)
		t.Equal([]subscription.DeliveryDay{{
			Weekday:   fixtures.Subscription.DEFAULT_DELIVERY_WEEKDAY,
			StartHour: fixtures.Subscription.DEFAULT_DELIVERY_START_HOUR,
			EndHour:   fixtures.Subscription.DEFAULT_DELIVERY_END_HOUR,
		}}, item.DeliveryDays)
	})

	t.Run("should show the amount of the purchase, unpaid, without the charge at the provider", func() {
		p := fixtures.Subscription.NewPurchase(t.T(), &fixtures.PurchaseInput{
			Prices: []uint{1000}, Cycles: 4, Unpaid: true,
		})

		found := fixtures.HTTP.NewClient(t.T(), p.Customer).GET(fixtures.Subscription.URI + p.ID).
			Expect().
			Status(http.StatusOK).
			JSON().Object()

		found.HasValue("amount", 1000*4)
		found.NotContainsKey("paidAt")
		found.NotContainsKey("externalPaymentId")
	})

	t.Run("should let the tenant owner get a customer's subscription", func() {
		p := fixtures.Subscription.NewPurchase(t.T(), &fixtures.PurchaseInput{Unpaid: true})

		found, _ := fixtures.Subscription.GetByID(t.T(), p.ID, p.Owner)

		t.Equal(p.ID, found.ID)
	})

	// A member who selects another tenant shops there as a customer: they see their own purchases in it.
	t.Run("should let a tenant member who selects another tenant see their own subscriptions there", func() {
		p := fixtures.Subscription.NewPurchase(t.T(), &fixtures.PurchaseInput{Unpaid: true})
		ownTenant := fixtures.Tenant.Create(t.T(), nil)
		member := fixtures.Auth.TenantOwnerAuth(t.T(), ownTenant.ID, ownTenant.UserID)
		member.TenantID = p.Customer.TenantID
		boughtID := fixtures.Subscription.Create(t.T(), &usecases.CreateInput{
			CheckoutKey:  uuid.Must(uuid.NewV7()).String(),
			Items:        []usecases.CreateItemInput{{ProductID: p.ProductIDs[0], Quantity: 1}},
			DeliveryDays: p.Body.DeliveryDays,
			TotalCycles:  1,
		}, member)

		found, _ := fixtures.Subscription.GetByID(t.T(), boughtID, member)
		t.Equal(boughtID, found.ID)
		fixtures.HTTP.NewClient(t.T(), member).GET(fixtures.Subscription.URI + p.ID).
			Expect().
			Status(http.StatusNotFound)
	})

	t.Run("should return 404 to another customer, another tenant, and the customer in another tenant", func() {
		p := fixtures.Subscription.NewPurchase(t.T(), &fixtures.PurchaseInput{Unpaid: true})

		for _, auth := range fixtures.Subscription.Strangers(t.T(), p) {
			fixtures.HTTP.NewClient(t.T(), auth).GET(fixtures.Subscription.URI + p.ID).
				Expect().
				Status(http.StatusNotFound)
		}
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
	t.Run("should activate the subscription, paid, when the provider's webhook arrives", func() {
		p := fixtures.Subscription.NewPurchase(t.T(), &fixtures.PurchaseInput{Unpaid: true})
		unpaid := fixtures.Subscription.GetPurchase(t.T(), p)
		t.Equal(subscription.StatusPendingPayment, unpaid.Status)

		status := fixtures.Subscription.PaymentReceived(t.T(), p.ID, unpaid.Amount)

		t.Equal(http.StatusOK, status)
		paid := fixtures.Subscription.GetPurchase(t.T(), p)
		t.Equal(subscription.StatusActive, paid.Status)
		t.NotNil(paid.PaidAt)
	})

	t.Run("should record when the provider confirmed the payment, not when its webhook arrived", func() {
		p := fixtures.Subscription.NewPurchase(t.T(), &fixtures.PurchaseInput{Unpaid: true})
		confirmedAt := time.Now().Add(-26 * time.Hour).Truncate(time.Second)

		amount := fixtures.Subscription.GetPurchase(t.T(), p).Amount
		status := fixtures.Subscription.PaymentReceivedAt(t.T(), p.ID, amount, confirmedAt)

		t.Equal(http.StatusOK, status)
		paid := fixtures.Subscription.GetPurchase(t.T(), p)
		t.Require().NotNil(paid.PaidAt)
		t.True(confirmedAt.Equal(*paid.PaidAt))
	})

	t.Run("should accept a charge of zero without paying for it", func() {
		p := fixtures.Subscription.NewPurchase(t.T(), &fixtures.PurchaseInput{Unpaid: true})

		status := fixtures.Subscription.PaymentReceived(t.T(), p.ID, 0)

		t.Equal(http.StatusOK, status)
		t.Equal(subscription.StatusPendingPayment, fixtures.Subscription.GetPurchase(t.T(), p).Status)
	})

	// Decided in the TODO item "Webhook com dado incorreto no evento": today it answers 400, and Stripe retries.
	t.Run("should not make Stripe retry an event without the subscription, the amount or the time", func() {
		t.T().Skip("Pending: TODO, webhook with missing data in the event")
	})

	t.Run("should ignore a repeated webhook", func() {
		p := fixtures.Subscription.NewPurchase(t.T(), nil)
		before := fixtures.Subscription.GetPurchase(t.T(), p)

		status := fixtures.Subscription.PaymentReceived(t.T(), p.ID, before.Amount)

		t.Equal(http.StatusOK, status)
		t.Equal(before, fixtures.Subscription.GetPurchase(t.T(), p))
	})

	t.Run("should accept a charge whose amount is not the subscription's without paying for it", func() {
		p := fixtures.Subscription.NewPurchase(t.T(), &fixtures.PurchaseInput{Unpaid: true})

		amount := fixtures.Subscription.GetPurchase(t.T(), p).Amount
		status := fixtures.Subscription.PaymentReceived(t.T(), p.ID, amount+1)

		t.Equal(http.StatusOK, status)
		t.Equal(subscription.StatusPendingPayment, fixtures.Subscription.GetPurchase(t.T(), p).Status)
		t.Nil(fixtures.Subscription.GetPurchase(t.T(), p).PaidAt)
	})

	t.Run("should reject a webhook not signed with the webhook secret", func() {
		p := fixtures.Subscription.NewPurchase(t.T(), &fixtures.PurchaseInput{Unpaid: true})

		amount := fixtures.Subscription.GetPurchase(t.T(), p).Amount
		status := fixtures.Subscription.PaymentReceivedSignedWith(t.T(), p.ID, amount, "whsec_forged")

		t.Equal(errs.ErrInvalidWebhookSignature.Status, status)
		t.Equal(subscription.StatusPendingPayment, fixtures.Subscription.GetPurchase(t.T(), p).Status)
	})

	t.Run("should accept the charge of a subscription the API does not know without paying anything", func() {
		p := fixtures.Subscription.NewPurchase(t.T(), &fixtures.PurchaseInput{Unpaid: true})

		status := fixtures.Subscription.PaymentReceived(t.T(), uuid.Must(uuid.NewV7()).String(), 1000)

		t.Equal(http.StatusOK, status)
		t.Equal(subscription.StatusPendingPayment, fixtures.Subscription.GetPurchase(t.T(), p).Status)
	})

	// The subscription already has a charge at Stripe, and only POST /payment/charge creates one.
	t.Run("should accept the success of another charge of the subscription without paying for it", func() {
		t.T().Skip(needsStripe)
	})

	t.Run("should refund a charge that matches no payment", func() {
		t.T().Skip("Pending: delivery 5, automatic refund of unexpected charges")
	})

	t.Run("should record the decline the provider sends by webhook", func() {
		t.T().Skip("Pending: delivery 2, declined payment")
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

	t.Run("should return 403 FORBIDDEN to a customer and to a tenant owner", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)

		for _, auth := range []fixtures.RequestContext{
			fixtures.Auth.UserAuth(t.T(), tenant.ID, ""),
			fixtures.Auth.TenantOwnerAuth(t.T(), tenant.ID, tenant.UserID),
		} {
			fixtures.HTTP.NewClient(t.T(), auth).GET(fixtures.Subscription.BackofficeURI).
				WithQueryObject(map[string]any{"Page": 0, "PageSize": 10}).
				Expect().
				Status(http.StatusForbidden).
				JSON().Object().HasValue("code", errs.ErrForbidden.Code)
		}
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
	t.Run("should show each subscription's amount in the customer's page", func() {
		p := fixtures.Subscription.NewPurchase(t.T(), &fixtures.PurchaseInput{
			Prices: []uint{1000}, Cycles: 4, Unpaid: true,
		})

		page := fixtures.Subscription.PurchasesOf(t.T(), p)

		t.Require().Len(page, 1)
		t.EqualValues(1000*4, page[0].Amount)
	})

	t.Run("should create one subscription with every product, charged once", func() {
		p := fixtures.Subscription.NewPurchase(t.T(), &fixtures.PurchaseInput{
			Prices: []uint{1000, 333}, Cycles: 5, Unpaid: true,
			Config: &g.UpsertConfigInput{
				DiscountRules: []g.DiscountRule{{CyclesThreshold: 5, Discount: 10}},
			},
		})

		created := fixtures.Subscription.GetPurchase(t.T(), p)
		t.Len(created.Items, 2)
		// Every cycle at once, with each product's discount rounded on its own: 1000-100 and 333-33.
		t.EqualValues((900+300)*5, created.Amount)

		page := new(g.PaginateOutput)
		fixtures.HTTP.NewClient(t.T(), p.Customer).GET(fixtures.Subscription.URI).
			Expect().
			Status(http.StatusOK).
			JSON().Decode(page)
		t.Len(page.Data, 1)
	})

	t.Run("should store each product's unit price and discounts as sold, unchanged by later catalog changes", func() {
		p := fixtures.Subscription.NewPurchase(t.T(), &fixtures.PurchaseInput{
			Prices: []uint{1000}, Cycles: 5, Unpaid: true,
			Config: &g.UpsertConfigInput{
				DiscountRules: []g.DiscountRule{{CyclesThreshold: 5, Discount: 10}},
			},
		})

		fixtures.HTTP.NewClient(t.T(), p.Owner).PATCH(fixtures.Product.URI + p.ProductIDs[0]).
			WithJSON(map[string]any{"price": 9999, "name": "Renamed"}).
			Expect().
			StatusRange(httpexpect.Status2xx)

		item := fixtures.Subscription.GetPurchase(t.T(), p).Items[0]
		t.Equal("Product 0", item.ProductName)
		t.EqualValues(1000, item.UnitPrice)
		t.EqualValues(100, item.CycleDiscount)
	})

	t.Run("should return the existing subscription when the same checkout key is retried", func() {
		p := fixtures.Subscription.NewPurchase(t.T(), &fixtures.PurchaseInput{Unpaid: true})

		// Also when the retries arrive at once, as a double click sends them.
		purchases := make([]string, 4)
		var wg sync.WaitGroup
		for index := range purchases {
			wg.Go(func() { purchases[index] = fixtures.Subscription.Create(t.T(), &p.Body, p.Customer) })
		}
		wg.Wait()

		for _, purchase := range purchases {
			t.Equal(p.ID, purchase)
		}
		t.Len(fixtures.Subscription.PurchasesOf(t.T(), p), 1)

		p.Body.CheckoutKey = uuid.Must(uuid.NewV7()).String()
		for index := range purchases {
			wg.Go(func() { purchases[index] = fixtures.Subscription.Create(t.T(), &p.Body, p.Customer) })
		}
		wg.Wait()

		for _, purchase := range purchases {
			t.Equal(purchases[0], purchase)
		}
		t.NotEqual(p.ID, purchases[0])
	})

	// The key is only looked up when the insert finds it taken: a retry is validated again first.
	t.Run("should answer 404 PRODUCT_NOT_FOUND on a retry after a product was taken off sale", func() {
		p := fixtures.Subscription.NewPurchase(t.T(), &fixtures.PurchaseInput{Unpaid: true})
		fixtures.HTTP.NewClient(t.T(), p.Owner).DELETE(fixtures.Product.URI + p.ProductIDs[0]).
			Expect().
			StatusRange(httpexpect.Status2xx)

		fixtures.HTTP.NewClient(t.T(), p.Customer).POST(fixtures.Subscription.URI).
			WithJSON(p.Body).
			Expect().
			Status(http.StatusNotFound).
			JSON().Object().HasValue("code", errs.ErrProductNotFound.Code)
		t.Len(fixtures.Subscription.PurchasesOf(t.T(), p), 1)
	})

	t.Run("should answer 409 when another user sends an existing checkout key", func() {
		p := fixtures.Subscription.NewPurchase(t.T(), &fixtures.PurchaseInput{Unpaid: true})

		anotherCustomer := fixtures.Auth.UserAuth(t.T(), p.Customer.TenantID, "")
		fixtures.HTTP.NewClient(t.T(), anotherCustomer).POST(fixtures.Subscription.URI).
			WithJSON(p.Body).
			Expect().
			Status(http.StatusConflict).
			JSON().Object().HasValue("code", errs.ErrCheckoutKeyConflict.Code)
	})

	t.Run("should reject a checkout key that is not a UUIDv7 or whose time is out of tolerance", func() {
		p := fixtures.Subscription.NewPurchase(t.T(), &fixtures.PurchaseInput{Unpaid: true})

		for _, key := range []string{
			uuid.NewString(),
			fixtures.UUIDv7At(time.Now().Add(24 * time.Hour)),
			fixtures.UUIDv7At(time.Now().Add(-24 * time.Hour)),
		} {
			p.Body.CheckoutKey = key
			fixtures.HTTP.NewClient(t.T(), p.Customer).POST(fixtures.Subscription.URI).
				WithJSON(p.Body).
				Expect().
				Status(http.StatusBadRequest).
				JSON().Object().HasValue("code", errs.ErrInvalidCheckoutKey.Code)
		}
	})
}

func (t *TestSuite) Test_SubscriptionIntegration_TenantChanges() {
	t.Run("should keep the deliveries already scheduled when the tenant raises its cutoff and lead time", func() {
		p := fixtures.Subscription.NewPurchase(t.T(), &fixtures.PurchaseInput{Cycles: 4})
		before := fixtures.Subscription.Deliveries(t.T(), p.ID)
		t.Require().Len(before, 1)

		fixtures.Subscription.UpsertConfig(t.T(), &g.UpsertConfigInput{
			MaxAttemptsPerOrder: 1, CutoffOffsetMinutes: 12 * 60, OrderLeadMinutes: 24 * 60,
		}, p.Owner)
		fixtures.Subscription.CreateDeliveries(t.T(), time.Now().UTC())

		t.Equal(before, fixtures.Subscription.Deliveries(t.T(), p.ID))
		t.EqualValues(3, fixtures.Subscription.GetPurchase(t.T(), p).Items[0].RemainingCycles)
	})

	t.Run("should keep delivering a product taken off sale to its current subscribers", func() {
		p := fixtures.Subscription.NewPurchase(t.T(), &fixtures.PurchaseInput{
			Cycles: 3, Days: fixtures.Subscription.EveryDay(10, 12),
		})
		fixtures.HTTP.NewClient(t.T(), p.Owner).DELETE(fixtures.Product.URI + p.ProductIDs[0]).
			Expect().
			StatusRange(httpexpect.Status2xx)

		fixtures.Subscription.RunDays(t.T(), 7)

		t.Equal(3, fixtures.Subscription.DeliveredCount(t.T(), p))
	})
}

func (t *TestSuite) Test_SubscriptionIntegration_Deliveries() {

	t.Run("should decrement remaining cycles only when a delivery is generated", func() {
		p := fixtures.Subscription.NewPurchase(t.T(), &fixtures.PurchaseInput{
			Cycles: 3, Days: fixtures.Subscription.EveryDay(10, 12),
		})
		now := time.Now().UTC()

		for day := range 6 {
			at := now.AddDate(0, 0, day)
			fixtures.Subscription.CreateDeliveries(t.T(), at)
			fixtures.Subscription.CreateDeliveries(t.T(), at)

			remaining := int(fixtures.Subscription.GetPurchase(t.T(), p).Items[0].RemainingCycles)
			t.Equal(3, remaining+fixtures.Subscription.DeliveredCount(t.T(), p), "running twice uses no extra cycle")
		}

		t.Equal(3, fixtures.Subscription.DeliveredCount(t.T(), p))
	})

	t.Run("should create no deliveries and take no cycles when another run changed the subscription after this run loaded it, even when the deliveries are for other days", func() {
		// Protects against a lost update: a run writing what it loaded would overwrite the other run's cycles.
		p := fixtures.Subscription.NewPurchase(t.T(), &fixtures.PurchaseInput{
			Cycles: 3, Days: fixtures.Subscription.EveryDay(10, 12),
		})
		// Past the lead time, one day is due. A day later, that day's cutoff has passed and only the next is due, so
		// the two runs create different deliveries and the unique key cannot be what stops the stale run.
		stale := time.Now().UTC().AddDate(0, 0, 2)
		fixtures.Subscription.BeforeDeliveriesAreWritten(t.T(), func() {
			fixtures.Subscription.CreateDeliveries(t.T(), stale.AddDate(0, 0, 1))
		})

		fixtures.Subscription.CreateDeliveries(t.T(), stale)

		delivered := fixtures.Subscription.DeliveredCount(t.T(), p)
		remaining := int(fixtures.Subscription.GetPurchase(t.T(), p).Items[0].RemainingCycles)
		t.Equal(1, delivered, "only the other run's delivery")
		t.Equal(3, remaining+delivered, "no cycle lost and none given away")
	})

	t.Run("should schedule deliveries in the tenant's timezone", func() {
		p := fixtures.Subscription.NewPurchase(t.T(), &fixtures.PurchaseInput{
			Cycles: 2, Unpaid: true, Days: []subscription.DeliveryDay{{Weekday: 3, StartHour: 1, EndHour: 4}},
		})
		fixtures.Tenant.SetTimezone(t.T(), p.Customer.TenantID, "Asia/Tokyo")
		fixtures.Subscription.Pay(t.T(), p.ID, p.Customer)

		fixtures.Subscription.RunDays(t.T(), 9)

		tokyo, err := time.LoadLocation("Asia/Tokyo")
		t.Require().NoError(err)
		deliveries := fixtures.Subscription.Deliveries(t.T(), p.ID)
		t.Require().NotEmpty(deliveries)
		for _, delivery := range deliveries {
			// Wednesday at 1:00 in Tokyo is still Tuesday in UTC.
			t.Equal(time.Wednesday, delivery.ScheduledDate.In(tokyo).Weekday())
			t.Equal(1, delivery.ScheduledDate.In(tokyo).Hour())
			t.Equal(time.Tuesday, delivery.ScheduledDate.Weekday())
			t.EqualValues(1, delivery.StartHour)
		}
	})

	t.Run("should deliver the products of one subscription together when they start at the same hour of the same day, and the others separately", func() {
		p := fixtures.Subscription.NewPurchase(t.T(), &fixtures.PurchaseInput{
			Prices: []uint{1000, 1000, 1000}, Cycles: 1, Days: fixtures.Subscription.EveryDay(10, 12),
			ItemDays: map[int][]subscription.DeliveryDay{2: fixtures.Subscription.EveryDay(15, 18)},
		})

		fixtures.Subscription.RunDays(t.T(), 4)

		deliveries := fixtures.Subscription.Deliveries(t.T(), p.ID)
		t.Require().Len(deliveries, 2)
		for _, delivery := range deliveries {
			ids := make([]string, 0, len(delivery.Items))
			for _, item := range delivery.Items {
				ids = append(ids, item.ProductID)
			}
			if delivery.StartHour == 15 {
				t.Equal([]string{p.ProductIDs[2]}, ids)

				continue
			}
			t.Equal([]string{p.ProductIDs[0], p.ProductIDs[1]}, ids)
		}
	})

	t.Run("should deliver both products when a customer has two subscriptions with the same delivery day and hour", func() {
		first := fixtures.Subscription.NewPurchase(t.T(), &fixtures.PurchaseInput{Cycles: 2})
		second := fixtures.Subscription.BuyAgain(t.T(), first)
		t.Require().NotEqual(first.ID, second.ID)

		fixtures.Subscription.RunDays(t.T(), 16)

		firstDeliveries := fixtures.Subscription.Deliveries(t.T(), first.ID)
		secondDeliveries := fixtures.Subscription.Deliveries(t.T(), second.ID)
		t.Require().Len(firstDeliveries, 2)
		t.Require().Len(secondDeliveries, 2)
		for index := range firstDeliveries {
			t.True(firstDeliveries[index].ScheduledDate.Equal(secondDeliveries[index].ScheduledDate))
			t.Require().Len(firstDeliveries[index].Items, 1)
			t.Equal(first.ProductIDs[0], firstDeliveries[index].Items[0].ProductID)
			t.Require().Len(secondDeliveries[index].Items, 1)
			t.Equal(second.ProductIDs[0], secondDeliveries[index].Items[0].ProductID)
		}
		t.EqualValues(0, fixtures.Subscription.GetPurchase(t.T(), first).Items[0].RemainingCycles)
		t.EqualValues(0, fixtures.Subscription.GetPurchase(t.T(), second).Items[0].RemainingCycles)
	})

	t.Run("should show the tenant a single delivery when a customer has two subscriptions with the same delivery day and hour", func() {
		t.T().Skip("Pending: tenant's delivery list")
	})

	t.Run("should use the shortest window when products delivered together end at different hours", func() {
		p := fixtures.Subscription.NewPurchase(t.T(), &fixtures.PurchaseInput{
			Prices: []uint{1000, 1000}, Cycles: 1, Days: fixtures.Subscription.EveryDay(10, 18),
			ItemDays: map[int][]subscription.DeliveryDay{1: fixtures.Subscription.EveryDay(10, 12)},
		})

		fixtures.Subscription.RunDays(t.T(), 4)

		deliveries := fixtures.Subscription.Deliveries(t.T(), p.ID)
		t.Require().Len(deliveries, 1)
		t.EqualValues(10, deliveries[0].StartHour)
		t.EqualValues(12, deliveries[0].EndHour)
	})

	t.Run("should create no deliveries until the purchase is paid", func() {
		p := fixtures.Subscription.NewPurchase(t.T(), &fixtures.PurchaseInput{
			Cycles: 2, Days: fixtures.Subscription.EveryDay(10, 12), Unpaid: true,
		})

		fixtures.Subscription.RunDays(t.T(), 3)
		t.Empty(fixtures.Subscription.Deliveries(t.T(), p.ID))

		fixtures.Subscription.Pay(t.T(), p.ID, p.Customer)
		fixtures.Subscription.RunDays(t.T(), 5)
		t.Len(fixtures.Subscription.Deliveries(t.T(), p.ID), 2)
	})
}
