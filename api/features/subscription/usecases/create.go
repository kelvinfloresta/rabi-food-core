package usecases

import (
	"context"
	"errors"
	"fmt"
	"time"

	product_gateway "github.com/Rabi-IT/rabi-food-core/features/product/gateway"
	"github.com/Rabi-IT/rabi-food-core/features/subscription"
	g "github.com/Rabi-IT/rabi-food-core/features/subscription/gateway"
	"github.com/Rabi-IT/rabi-food-core/libs/database/filter"
	"github.com/Rabi-IT/rabi-food-core/libs/errs"
	"github.com/Rabi-IT/rabi-food-core/libs/logger"

	"github.com/google/uuid"
)

// CreateItemInput is one product of the purchase.
type CreateItemInput struct {
	ProductID string `json:"productId" validate:"required"`
	// The limits on quantity and cycles keep their product with the price far from overflowing.
	Quantity uint `json:"quantity" validate:"required,min=1,max=65535"`
	// DeliveryDays replaces the purchase's schedule for this product.
	DeliveryDays []subscription.DeliveryDay `json:"deliveryDays,omitempty" validate:"dive"`
}

// CreateInput contains all data required to create a subscription.
type CreateInput struct {
	TenantID     string                     `json:"-"`
	UserID       string                     `json:"-"`
	CheckoutKey  string                     `json:"checkoutKey"  validate:"required,uuid"`
	Items        []CreateItemInput          `json:"items"        validate:"required,min=1,dive"`
	DeliveryDays []subscription.DeliveryDay `json:"deliveryDays" validate:"required,min=1,dive"`
	TotalCycles  uint                       `json:"totalCycles"  validate:"required,min=1,max=65535"`
	Notes        string                     `json:"notes"`
}

func (c *CreateInput) Validate() error {
	seenProducts := make(map[string]struct{}, len(c.Items))
	for _, item := range c.Items {
		if _, exists := seenProducts[item.ProductID]; exists {
			return errs.DuplicateProduct(item.ProductID)
		}
		seenProducts[item.ProductID] = struct{}{}

		err := subscription.ValidateDeliveryDays(c.scheduleOf(item))
		if err != nil {
			return err
		}
	}

	return nil
}

func (c *CreateInput) scheduleOf(item CreateItemInput) []subscription.DeliveryDay {
	if len(item.DeliveryDays) > 0 {
		return item.DeliveryDays
	}

	return c.DeliveryDays
}

// Create creates one subscription with every product and the payment that covers all its cycles, and returns
// its ID, which is also what /payment/charge pays. It returns the existing subscription when the customer retries with the same checkout key, as long as the retry
// still passes validation (a product taken off sale in between fails it).
func (s *SubscriptionCase) Create(ctx context.Context, input CreateInput) (string, error) {
	err := input.Validate()
	if err != nil {
		return "", err
	}

	err = validateCheckoutKey(input.CheckoutKey, time.Now())
	if err != nil {
		return "", err
	}

	productIds := make([]string, 0, len(input.Items))
	for _, item := range input.Items {
		productIds = append(productIds, item.ProductID)
	}

	products, err := s.productCase.List(ctx, product_gateway.ListFilter{
		IDs:      productIds,
		IsActive: filter.True,
		TenantID: input.TenantID,
	})
	if err != nil {
		return "", fmt.Errorf("failed to fetch products: %w", err)
	}

	if len(products) != len(input.Items) {
		return "", missingProducts(input.Items, products)
	}

	config, err := s.gateway.GetConfig(ctx, input.TenantID)
	if err != nil {
		return "", fmt.Errorf("failed to fetch subscription config: %w", err)
	}

	if config == nil {
		return "", errs.ErrTenantSubscriptionNotConfigured
	}

	price, err := buildSubscriptionPricing(input.TotalCycles, input.Items, products, config.DiscountRules)
	if err != nil {
		return "", fmt.Errorf("failed to calculate price: %w", err)
	}

	id := uuid.Must(uuid.NewV7()).String()
	logger.GetWideEvent(ctx).SetSubscriptionID(id)

	purchase := buildPurchase(id, input, price, *config)
	err = subscription.ValidateItems(purchase.Items)
	if err != nil {
		return "", err
	}

	err = s.gateway.Create(ctx, purchase)
	if errors.Is(err, errs.ErrCheckoutKeyUsed) {
		return s.findByCheckoutKey(ctx, input)
	}
	if err != nil {
		return "", err
	}

	return id, nil
}

func buildPurchase(
	id string, input CreateInput, price buildSubscriptionPricingOutput, config g.GetConfigOutput,
) g.CreateInput {
	items := make([]subscription.Item, 0, len(price.Products))

	// price.Products follows the order of input.Items.
	for index, product := range price.Products {
		item := subscription.Item{
			ProductID:        product.ProductID,
			ProductName:      product.ProductName,
			Quantity:         product.Quantity,
			UnitPrice:        product.UnitPrice,
			QuantityDiscount: product.ItemsDiscount,
			CycleDiscount:    product.CycleDiscount,
			TotalCycles:      price.TotalCycles,
			RemainingCycles:  price.TotalCycles,
			DeliveryDays:     input.scheduleOf(input.Items[index]),
			Status:           subscription.ItemStatusActive,
			AutoRenew:        true,
		}
		items = append(items, item)
	}

	return g.CreateInput{
		ID:                  id,
		UserID:              input.UserID,
		TenantID:            input.TenantID,
		Status:              subscription.StatusPendingPayment,
		Items:               items,
		Notes:               input.Notes,
		CutoffOffsetMinutes: config.CutoffOffsetMinutes,
		MaxAttemptsPerOrder: config.MaxAttemptsPerOrder,
		CheckoutKey:         input.CheckoutKey,
		Amount:              price.PaymentAmount(),
	}
}

// findByCheckoutKey returns the subscription the customer already bought with the key: a retry, or a double click
// whose other request arrived first. Only purchases whose key is taken pay for this read.
func (s *SubscriptionCase) findByCheckoutKey(ctx context.Context, input CreateInput) (string, error) {
	existing, err := s.gateway.GetByCheckoutKey(ctx, g.GetByCheckoutKeyFilter{
		CheckoutKey: input.CheckoutKey,
	})
	if err != nil {
		return "", err
	}

	if existing == nil || existing.UserID != input.UserID || existing.TenantID != input.TenantID {
		return "", errs.ErrCheckoutKeyConflict
	}

	logger.GetWideEvent(ctx).SetSubscriptionID(existing.ID)

	return existing.ID, nil
}

// missingProducts identifies which of the requested products were not found.
func missingProducts(requestedItems []CreateItemInput, foundProducts []product_gateway.ListOutput) error {
	foundProductIDs := make(map[string]struct{}, len(foundProducts))
	for _, product := range foundProducts {
		foundProductIDs[product.ID] = struct{}{}
	}

	missingProductIDs := make([]string, 0)
	for _, item := range requestedItems {
		if _, exists := foundProductIDs[item.ProductID]; !exists {
			missingProductIDs = append(missingProductIDs, item.ProductID)
		}
	}

	return errs.ProductNotFound(missingProductIDs...)
}
