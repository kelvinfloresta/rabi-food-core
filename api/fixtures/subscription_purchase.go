package fixtures

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	product_gateway "github.com/Rabi-IT/rabi-food-core/features/product/gateway"
	domain "github.com/Rabi-IT/rabi-food-core/features/subscription"
	g "github.com/Rabi-IT/rabi-food-core/features/subscription/gateway"
	c "github.com/Rabi-IT/rabi-food-core/features/subscription/usecases"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type PurchaseInput struct {
	Prices []uint // one product for each; default one of 1000
	Cycles uint   // default 4
	// Days is the schedule of the purchase. By default it has one delivery a few hours from now, so a paid
	// purchase already has a delivery, still open to changes.
	Days     []domain.DeliveryDay
	ItemDays map[int][]domain.DeliveryDay
	Config   *g.UpsertConfigInput // default: no discounts, no cutoff
	Unpaid   bool
}

// Purchase is a subscription of a customer to products of a new tenant, with everything a test needs to act on it.
type Purchase struct {
	ID         string
	Owner      RequestContext
	Customer   RequestContext
	ProductIDs []string
	Body       c.CreateInput
	// Items as they were right after the purchase.
	Items []domain.Item
}

// NewPurchase subscribes a customer to new products of a new tenant. A nil input buys one product, paid.
func (f subscriptionFixture) NewPurchase(t *testing.T, input *PurchaseInput) Purchase {
	t.Helper()

	if input == nil {
		input = &PurchaseInput{}
	}
	if input.Prices == nil {
		input.Prices = []uint{1000} //nolint:mnd
	}
	if input.Cycles == 0 {
		input.Cycles = 4 //nolint:mnd
	}
	if input.Days == nil {
		day, _ := f.slotIn(t, 4*time.Hour) //nolint:mnd
		input.Days = []domain.DeliveryDay{day}
	}
	if input.Config == nil {
		input.Config = &g.UpsertConfigInput{}
	}
	input.Config.MaxAttemptsPerOrder = Subscription.DEFAULT_MAX_ATTEMPTS_PER_ORDER

	tenant := Tenant.Create(t, nil)
	purchase := Purchase{
		Owner:    Auth.TenantOwnerAuth(t, tenant.ID, tenant.UserID),
		Customer: Auth.UserAuth(t, tenant.ID, ""),
		Body: c.CreateInput{
			CheckoutKey:  uuid.Must(uuid.NewV7()).String(),
			DeliveryDays: input.Days,
			TotalCycles:  input.Cycles,
		},
	}
	f.UpsertConfig(t, input.Config, purchase.Owner)

	for index, price := range input.Prices {
		productID := f.newProduct(t, purchase, fmt.Sprintf("Product %d", index), price)
		purchase.ProductIDs = append(purchase.ProductIDs, productID)
		purchase.Body.Items = append(purchase.Body.Items, c.CreateItemInput{
			ProductID: productID, Quantity: 1, DeliveryDays: input.ItemDays[index],
		})
	}

	purchase.ID = f.Create(t, &purchase.Body, purchase.Customer)
	if !input.Unpaid {
		f.Pay(t, purchase.ID, purchase.Customer)
	}
	purchase.Items = f.GetPurchase(t, purchase).Items

	return purchase
}

// BuyAgain subscribes the same customer to another product of the same tenant, with the same schedule.
func (f subscriptionFixture) BuyAgain(t *testing.T, previous Purchase) Purchase {
	t.Helper()

	again := previous
	again.ProductIDs = []string{f.newProduct(t, previous, "Another product", 1000)} //nolint:mnd
	again.Body.CheckoutKey = uuid.Must(uuid.NewV7()).String()
	again.Body.Items = []c.CreateItemInput{{ProductID: again.ProductIDs[0], Quantity: 1}}

	again.ID = f.Create(t, &again.Body, again.Customer)
	f.Pay(t, again.ID, again.Customer)
	again.Items = f.GetPurchase(t, again).Items

	return again
}

func (subscriptionFixture) newProduct(t *testing.T, purchase Purchase, name string, price uint) string {
	t.Helper()

	return Product.Create(t, &product_gateway.CreateInput{
		Name:       name,
		CategoryID: Category.Create(t, nil, purchase.Owner),
		Unit:       "un",
		Price:      price,
		IsActive:   true,
	}, purchase.Owner)
}

// Strangers are users who must not reach the purchase.
func (subscriptionFixture) Strangers(t *testing.T, purchase Purchase) []RequestContext {
	t.Helper()

	otherTenant := Tenant.Create(t, nil)

	return []RequestContext{
		Auth.UserAuth(t, purchase.Customer.TenantID, ""),
		// Sends the purchase's tenant in the header: the token decides.
		{
			Token:    Auth.TenantOwnerToken(t, otherTenant.UserID, otherTenant.ID),
			TenantID: purchase.Customer.TenantID,
		},
		{Token: purchase.Customer.Token, TenantID: otherTenant.ID},
	}
}

// GetPurchase reads the purchase as its customer sees it.
func (f subscriptionFixture) GetPurchase(t *testing.T, purchase Purchase) g.GetByIDOutput {
	t.Helper()

	found, _ := f.GetByID(t, purchase.ID, purchase.Customer)

	return found
}

// PurchasesOf lists the subscriptions of the purchase's customer.
func (subscriptionFixture) PurchasesOf(t *testing.T, purchase Purchase) []g.PaginateData {
	t.Helper()

	page := new(g.PaginateOutput)
	HTTP.NewClient(t, purchase.Customer).GET(Subscription.URI).
		WithQueryObject(map[string]any{"Page": 0, "PageSize": 50}).
		Expect().
		Status(http.StatusOK).
		JSON().Decode(page)

	return page.Data
}

// DeliveredCount counts the deliveries that carry the first product of the purchase.
func (f subscriptionFixture) DeliveredCount(t *testing.T, purchase Purchase) int {
	t.Helper()

	count := 0
	for _, delivery := range f.Deliveries(t, purchase.ID) {
		for _, carried := range delivery.Items {
			if carried.ProductID == purchase.ProductIDs[0] {
				count++
			}
		}
	}

	return count
}

// RunDays runs the delivery job twice a day for the next days.
func (f subscriptionFixture) RunDays(t *testing.T, days int) {
	t.Helper()

	now := time.Now().UTC()
	for run := range days * 2 {
		f.CreateDeliveries(t, now.Add(time.Duration(run)*12*time.Hour)) //nolint:mnd
	}
}

// slotIn is a weekly delivery whose next occurrence is the full hour up to wait from now, and that instant.
func (subscriptionFixture) slotIn(t *testing.T, wait time.Duration) (domain.DeliveryDay, time.Time) {
	t.Helper()

	location, err := time.LoadLocation(Tenant.DEFAULT_TIMEZONE)
	require.NoError(t, err)

	at := time.Now().In(location).Add(wait).Truncate(time.Hour)
	start := uint8(at.Hour())

	return domain.DeliveryDay{Weekday: uint8(at.Weekday()), StartHour: start, EndHour: min(start+2, 23)}, at //nolint:mnd
}

// EveryDay is a delivery on each weekday in the same hours.
func (subscriptionFixture) EveryDay(startHour, endHour uint8) []domain.DeliveryDay {
	days := make([]domain.DeliveryDay, 0, 7) //nolint:mnd
	for weekday := range uint8(7) {          //nolint:mnd
		days = append(days, domain.DeliveryDay{Weekday: weekday, StartHour: startHour, EndHour: endHour})
	}

	return days
}
