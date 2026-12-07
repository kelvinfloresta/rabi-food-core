import { useEffect, useMemo, useRef, useState } from "react"
import { useTranslation } from "react-i18next"
import { Link, useLoaderData, useRouteLoaderData } from "react-router"

import { BOTTOM_NAV_HEIGHT, BottomNav } from "~/components/bottom-nav"
import { ProductSheet } from "~/components/subscription/product-sheet"
import SubscriptionDrawer from "~/components/subscription/subscription-drawer"
import type { AccountProfile, SubscriptionConfig } from "~/components/subscription/types"
import { apiClient } from "~/lib/api.server"
import { getAccessToken } from "~/lib/session.server"
import { resolveTenant } from "~/lib/tenant.server"
import { CategoryBar } from "~/routes/storefront/_components/category-bar"
import { useScrollSpy } from "~/routes/storefront/_components/use-scroll-spy"

import type { Route } from "./+types/storefront-page"
import InstitutionalPage from "./institutional-page"

type Product = {
  readonly id: string
  readonly name: string
  readonly description: string
  readonly photo: string
  readonly categoryId: string
  readonly unit: string
  readonly price: number
  readonly discountRules: readonly { quantityThreshold: number; discount: number }[]
}

type Category = { readonly id: string; readonly name: string }

// Section for products whose category was deleted, shown last (decision 011).
const OTHER_CATEGORY_ID = "other"

type CatalogResponse = {
  readonly products: readonly Product[]
  readonly categories: readonly Category[]
}

export async function loader({ request, context }: Route.LoaderArgs) {
  const tenant = await resolveTenant(request)
  if (!tenant) return { tenant: null, categories: [] as Category[], products: [] as Product[], config: null, isLoggedIn: false, stripePublishableKey: "", userName: null }

  const api = apiClient(tenant.id)
  const token = getAccessToken(context)

  const [catalogRes, configRes, profileRes] = await Promise.all([
    api.get<CatalogResponse>("/product/catalog"),
    api.get<SubscriptionConfig>("/subscription/config"),
    token ? api.get<AccountProfile>("/user/me", undefined, token) : Promise.resolve(null),
  ])

  return {
    tenant,
    products: catalogRes.ok ? catalogRes.data.products : [],
    categories: catalogRes.ok ? catalogRes.data.categories : [],
    config: configRes.ok ? configRes.data : null,
    isLoggedIn: token !== null,
    stripePublishableKey: process.env.STRIPE_PUBLISHABLE_KEY ?? "",
    userName: profileRes?.ok ? (profileRes.data.name ?? null) : null,
  }
}

function formatPrice(cents: number): string {
  return (cents / 100).toLocaleString("pt-BR", { style: "currency", currency: "BRL" })
}

export default function StorefrontHome() {
  const { tenant } = useLoaderData<typeof loader>()
  if (!tenant) return <InstitutionalPage />

  return <StorefrontCatalog />
}

function StorefrontCatalog() {
  const { categories, products, config, isLoggedIn, stripePublishableKey } = useLoaderData<typeof loader>()
  const { t } = useTranslation()
  const layout = useRouteLoaderData("routes/storefront/layout") as { tenant: { name: string } }
  const [bottomPadding, setBottomPadding] = useState(0)
  const [detailProduct, setDetailProduct] = useState<Product | null>(null)
  const [drawerOpen, setDrawerOpen] = useState(false)
  const [drawerInitialProductId, setDrawerInitialProductId] = useState<string | null>(null)

  const mainRef = useRef<HTMLDivElement>(null)
  const firstTitleRef = useRef<HTMLHeadingElement>(null)

  const titleGap = firstTitleRef.current
    ? parseFloat(getComputedStyle(firstTitleRef.current).marginBottom)
    : 0

  const otherCategoryName = t("storefront.otherCategory")
  const categorySections = useMemo(
    () => withOtherCategory(categories, products, otherCategoryName),
    [categories, products, otherCategoryName],
  )

  const { activeCategoryId, offset, barRef, scrollToCategory } = useScrollSpy(categorySections, titleGap)

  const productsByCategory = categorySections.map((cat) => ({
    category: cat,
    products: products.filter((p) => productCategoryId(p) === cat.id),
  }))

  useEffect(() => {
    function calculate() {
      const main = mainRef.current
      const firstTitle = firstTitleRef.current
      if (!main || !firstTitle) return

      const gap = parseFloat(getComputedStyle(firstTitle).marginBottom)
      const sections = main.querySelectorAll("section")
      const lastSection = sections[sections.length - 1]
      if (!lastSection) return

      const navHeight = isLoggedIn ? BOTTOM_NAV_HEIGHT : 0
      const available = window.innerHeight - offset - gap - navHeight
      const lastHeight = lastSection.getBoundingClientRect().height
      setBottomPadding(Math.max(0, available - lastHeight))
    }

    calculate()
    window.addEventListener("resize", calculate)
    return () => window.removeEventListener("resize", calculate)
  }, [offset, productsByCategory, isLoggedIn])

  function subscribeProduct(productId: string) {
    setDrawerInitialProductId(productId)
    setDrawerOpen(true)
  }

  function closeDrawer() {
    setDrawerOpen(false)
    setDrawerInitialProductId(null)
  }

  return (
    <div className="min-h-screen bg-background text-foreground">
      <header className="border-b px-6 py-4">
        <h1 className="text-xl font-semibold">{layout?.tenant.name}</h1>
      </header>

      <div className="bg-primary/5 border-b border-primary/20 px-6 py-4 flex items-center justify-between gap-4">
        <div>
          <p className="text-sm font-semibold font-display">Receba sempre, sem esquecer</p>
          <p className="text-xs text-muted-foreground">Toque em um produto para montar sua cesta</p>
        </div>
        <Link
          to="/about-subscription"
          className="shrink-0 rounded-lg border border-primary/30 px-4 py-2 text-sm font-medium text-primary hover:bg-primary/5 transition-colors"
        >
          Entenda a assinatura
        </Link>
      </div>

      <CategoryBar
        ref={barRef}
        categories={categorySections}
        activeCategoryId={activeCategoryId}
        onCategoryClick={scrollToCategory}
      />

      <main
        ref={mainRef}
        className="mx-auto max-w-6xl px-4 py-6 space-y-10"
        style={{ paddingBottom: bottomPadding > 0 ? `${bottomPadding}px` : undefined }}
      >
        {productsByCategory.map(({ category, products: catProducts }, index) => {
          if (catProducts.length === 0) return null
          return (
            <section
              key={category.id}
              id={`category-${category.id}`}
              style={{ scrollMarginTop: `${offset}px` }}
            >
              <h2
                ref={index === 0 ? firstTitleRef : undefined}
                className="text-base font-semibold mb-4"
              >
                {category.name}
              </h2>
              <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-4">
                {catProducts.map((product) => (
                  <button
                    key={product.id}
                    type="button"
                    onClick={() => setDetailProduct(product)}
                    className="group rounded-xl border bg-card overflow-hidden hover:shadow-md transition-shadow text-left"
                  >
                    {product.photo && (
                      <img
                        src={product.photo}
                        alt={product.name}
                        className="aspect-square w-full object-cover group-hover:opacity-90 transition-opacity"
                      />
                    )}
                    {!product.photo && (
                      <div className="aspect-square w-full bg-muted flex items-center justify-center">
                        <span className="text-muted-foreground text-xs">Sem foto</span>
                      </div>
                    )}
                    <div className="p-3 space-y-1">
                      <p className="text-sm font-medium leading-snug line-clamp-2">{product.name}</p>
                      <p className="text-sm font-semibold text-primary">{formatPrice(product.price)}</p>
                      {product.unit && (
                        <p className="text-xs text-muted-foreground">por {product.unit}</p>
                      )}
                    </div>
                  </button>
                ))}
              </div>
            </section>
          )
        })}
      </main>

      <ProductSheet
        product={detailProduct}
        onClose={() => setDetailProduct(null)}
        onSubscribe={subscribeProduct}
      />

      <SubscriptionDrawer
        open={drawerOpen}
        onClose={closeDrawer}
        initialProductId={drawerInitialProductId}
        products={products}
        config={config}
        isLoggedIn={isLoggedIn}
        stripePublishableKey={stripePublishableKey}
      />

      {isLoggedIn && <BottomNav />}
    </div>
  )
}

function productCategoryId(product: Product): string {
  return product.categoryId || OTHER_CATEGORY_ID
}

function withOtherCategory(
  categories: readonly Category[],
  products: readonly Product[],
  otherName: string,
): readonly Category[] {
  if (!products.some((p) => !p.categoryId)) return categories

  return [...categories, { id: OTHER_CATEGORY_ID, name: otherName }]
}
