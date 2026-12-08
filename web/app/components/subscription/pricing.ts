import type { CycleDiscountRule, Product } from "./types"

export type ItemBreakdown = {
  readonly productId: string
  readonly name: string
  readonly quantity: number
  readonly unitPrice: number
  readonly subtotal: number
  readonly discountPercent: number
  readonly discountAmount: number
  readonly total: number
}

export type PricingResult = {
  readonly items: readonly ItemBreakdown[]
  readonly itemsTotal: number
  readonly itemsDiscount: number
  readonly cycleDiscountPercent: number
  readonly cycleDiscount: number
  readonly totalDiscount: number
  readonly paymentAmount: number
  readonly totalAmount: number
}

type SelectedItem = {
  readonly productId: string
  readonly quantity: number
}


// Mirrors buildSubscriptionPricing in api/features/subscription/usecases/build_subscription_pricing.go
export function calculatePricing(
  selectedItems: readonly SelectedItem[],
  products: readonly Product[],
  totalCycles: number,
  cycleDiscountRules: readonly CycleDiscountRule[],
): PricingResult {
  const productMap = new Map(products.map((p) => [p.id, p]))

  let cycleDiscountPercent = 0
  for (const rule of cycleDiscountRules) {
    if (totalCycles >= rule.cyclesThreshold && rule.discount > cycleDiscountPercent) {
      cycleDiscountPercent = rule.discount
    }
  }

  let itemsTotal = 0
  let itemsDiscount = 0
  let cycleDiscount = 0
  const items: ItemBreakdown[] = []

  for (const { productId, quantity } of selectedItems) {
    const product = productMap.get(productId)
    if (!product) continue

    const subtotal = product.price * quantity

    let discountPercent = 0
    for (const rule of product.discountRules ?? []) {
      if (quantity >= rule.quantityThreshold && rule.discount > discountPercent) {
        discountPercent = rule.discount
      }
    }

    const discountAmount = Math.trunc((subtotal * discountPercent) / 100)

    items.push({
      productId,
      name: product.name,
      quantity,
      unitPrice: product.price,
      subtotal,
      discountPercent,
      discountAmount,
      total: subtotal - discountAmount,
    })

    itemsTotal += subtotal
    itemsDiscount += discountAmount
    // Rounded for each product: rounding their sum instead can differ from the API by a few cents.
    cycleDiscount += Math.trunc(((subtotal - discountAmount) * cycleDiscountPercent) / 100)
  }

  // One delivery; every cycle is charged at once.
  const paymentAmount = itemsTotal - itemsDiscount - cycleDiscount

  return {
    items,
    itemsTotal,
    itemsDiscount,
    cycleDiscountPercent,
    cycleDiscount,
    totalDiscount: itemsDiscount + cycleDiscount,
    paymentAmount,
    totalAmount: paymentAmount * totalCycles,
  }
}

export function formatPrice(cents: number): string {
  return (cents / 100).toLocaleString("pt-BR", { style: "currency", currency: "BRL" })
}
