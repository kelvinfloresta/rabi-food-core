package usecases

import (
	product_gateway "github.com/Rabi-IT/rabi-food-core/features/product/gateway"
	g "github.com/Rabi-IT/rabi-food-core/features/subscription/gateway"
	"github.com/Rabi-IT/rabi-food-core/libs/errs"
)

// productPricing is the price of one delivery of a product.
type productPricing struct {
	ProductID     string
	ProductName   string
	Quantity      uint
	UnitPrice     uint
	ItemsTotal    uint
	ItemsDiscount uint
	CycleDiscount uint
}

func (p productPricing) DeliveryAmount() uint {
	return p.ItemsTotal - p.ItemsDiscount - p.CycleDiscount
}

// buildSubscriptionPricingOutput totals the price of one delivery of every product.
type buildSubscriptionPricingOutput struct {
	Products      []productPricing
	TotalCycles   uint
	ItemsTotal    uint
	ItemsDiscount uint
	CycleDiscount uint
}

// PaymentAmount is charged at once for every cycle.
func (b buildSubscriptionPricingOutput) PaymentAmount() uint {
	return (b.ItemsTotal - b.ItemsDiscount - b.CycleDiscount) * b.TotalCycles
}

// buildSubscriptionPricing rounds each discount once, per product and per delivery, and only adds and
// multiplies from there: credits and refunds are taken from the products, so their sum must be exactly the
// amount charged.
func buildSubscriptionPricing(
	totalCycles uint,
	items []CreateItemInput,
	products []product_gateway.ListOutput,
	cycleDiscountRules []g.DiscountRule,
) (buildSubscriptionPricingOutput, error) {
	pricing := buildSubscriptionPricingOutput{
		Products:    make([]productPricing, 0, len(items)),
		TotalCycles: totalCycles,
	}

	productMap := make(map[string]product_gateway.ListOutput, len(products))
	for _, p := range products {
		productMap[p.ID] = p
	}

	cycleDiscountPercent := uint(0)
	for _, rule := range cycleDiscountRules {
		if totalCycles >= rule.CyclesThreshold {
			cycleDiscountPercent = max(cycleDiscountPercent, uint(rule.Discount))
		}
	}

	for _, item := range items {
		product, exists := productMap[item.ProductID]
		if !exists {
			return buildSubscriptionPricingOutput{}, errs.ProductNotFound(item.ProductID)
		}

		subtotal := product.Price * item.Quantity
		discountPercent := uint(0)
		for _, rule := range product.DiscountRules {
			if item.Quantity >= rule.QuantityThreshold {
				discountPercent = max(discountPercent, rule.Discount)
			}
		}
		itemDiscount := subtotal * discountPercent / 100                        //nolint:mnd
		cycleDiscount := (subtotal - itemDiscount) * cycleDiscountPercent / 100 //nolint:mnd

		pricing.Products = append(pricing.Products, productPricing{
			ProductID:     product.ID,
			ProductName:   product.Name,
			Quantity:      item.Quantity,
			UnitPrice:     product.Price,
			ItemsTotal:    subtotal,
			ItemsDiscount: itemDiscount,
			CycleDiscount: cycleDiscount,
		})

		pricing.ItemsTotal += subtotal
		pricing.ItemsDiscount += itemDiscount
		pricing.CycleDiscount += cycleDiscount
	}

	return pricing, nil
}
