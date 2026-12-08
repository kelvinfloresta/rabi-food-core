import { redirect, useLoaderData } from "react-router"
import { useTranslation } from "react-i18next"
import { Package } from "lucide-react"
import type { Route } from "./+types/index"
import { resolveTenant } from "~/lib/tenant.server"
import { apiClient } from "~/lib/api.server"
import { getAccessToken } from "~/lib/session.server"
import { Button } from "~/components/ui/button"
import { BottomNav, BOTTOM_NAV_HEIGHT } from "~/components/bottom-nav"

const STATUS_LABELS = {
  pending_payment: "subscriptions.status.pendingPayment",
  active: "subscriptions.status.active",
  cancelled: "subscriptions.status.cancelled",
  expired: "subscriptions.status.expired",
} as const

const ITEM_STATUS_LABELS = {
  active: null,
  paused: "subscriptions.itemStatus.paused",
  cancelled: "subscriptions.itemStatus.cancelled",
} as const

const DECLINED_PAYMENT = "failed"

type SubscribedProduct = Readonly<{
  id: string
  productName: string
  quantity: number
  totalCycles: number
  remainingCycles: number
  status: keyof typeof ITEM_STATUS_LABELS
}>

type SubscriptionItem = Readonly<{
  id: string
  status: keyof typeof STATUS_LABELS
  items: readonly SubscribedProduct[]
  paymentAmount: number
  paymentStatus: string
  autoRenew: boolean
  createdAt: string
}>

type SubscriptionsResponse = Readonly<{
  data: readonly SubscriptionItem[]
  maxPages: number
}>

function formatPrice(cents: number): string {
  return (cents / 100).toLocaleString("pt-BR", { style: "currency", currency: "BRL" })
}

export async function loader({ request, context }: Route.LoaderArgs) {
  const tenant = await resolveTenant(request)
  if (!tenant) throw redirect("/")

  const token = getAccessToken(context)
  if (!token) throw redirect("/")

  const api = apiClient(tenant.id)
  const res = await api.get<SubscriptionsResponse>("/subscription/", undefined, token)

  const items: readonly SubscriptionItem[] = res.ok ? res.data.data : []

  const active = items.filter((s) => s.status === "active")
  const pending = items.filter((s) => s.status === "pending_payment")
  const ended = items.filter((s) => s.status === "cancelled" || s.status === "expired")

  return { active, pending, ended, hasFailed: !res.ok }
}

type SubscriptionCardProps = Readonly<{
  item: SubscriptionItem
}>

type ProductRowProps = Readonly<{
  product: SubscribedProduct
}>

function ProductRow({ product }: ProductRowProps) {
  const { t } = useTranslation()
  const statusLabel = ITEM_STATUS_LABELS[product.status]

  return (
    <li className="flex items-start gap-2">
      <Package className="size-4 shrink-0 mt-0.5 text-muted-foreground" />
      <div className="min-w-0">
        <p className="text-sm font-medium">
          {t("subscriptions.product", { quantity: product.quantity, name: product.productName })}
        </p>
        <p className="text-xs text-muted-foreground">
          {t("subscriptions.remainingCycles", { remaining: product.remainingCycles, total: product.totalCycles })}
        </p>
        {statusLabel && <p className="text-xs font-medium text-muted-foreground">{t(statusLabel)}</p>}
      </div>
    </li>
  )
}

function SubscriptionCard({ item }: SubscriptionCardProps) {
  const { t } = useTranslation()

  const isPending = item.status === "pending_payment"
  const isDeclined = isPending && item.paymentStatus === DECLINED_PAYMENT

  const statusClass =
    item.status === "active"
      ? "text-green-700 bg-green-50 border-green-200"
      : "text-muted-foreground bg-muted border-border"

  return (
    <div className="rounded-xl border bg-card p-4 space-y-3">
      <div className="flex items-start justify-between gap-2">
        <ul className="min-w-0 space-y-2">
          {item.items.map((product) => (
            <ProductRow key={product.id} product={product} />
          ))}
        </ul>
        <span className={`shrink-0 rounded-full border px-2 py-0.5 text-xs font-medium ${statusClass}`}>
          {t(STATUS_LABELS[item.status])}
        </span>
      </div>
      <dl className="flex items-baseline justify-between gap-2">
        <dt className="text-xs text-muted-foreground">{t("subscriptions.purchaseTotal")}</dt>
        <dd className="text-sm font-semibold text-primary">{formatPrice(item.paymentAmount)}</dd>
      </dl>
      {isDeclined && (
        <p className="text-sm text-destructive rounded-lg border border-destructive/30 bg-destructive/5 p-3">
          {t("subscriptions.paymentDeclined")}
        </p>
      )}
      {isPending && !isDeclined && (
        <p className="text-sm text-muted-foreground rounded-lg border bg-muted p-3">
          {t("subscriptions.paymentPending")}
        </p>
      )}
      {item.status === "active" && item.autoRenew && (
        <Button variant="outline" size="sm" disabled className="w-full">
          {t("subscriptions.cancelRenewal")}
        </Button>
      )}
    </div>
  )
}

export default function MySubscriptions() {
  const { active, pending, ended, hasFailed } = useLoaderData<typeof loader>()
  const { t } = useTranslation()

  const hasAny = active.length > 0 || pending.length > 0 || ended.length > 0

  return (
    <div className="min-h-screen bg-background text-foreground" style={{ paddingBottom: BOTTOM_NAV_HEIGHT + 16 }}>
      <header className="border-b px-6 py-4">
        <h1 className="text-xl font-semibold">{t("subscriptions.title")}</h1>
      </header>

      {hasFailed && (
        <p role="alert" className="px-6 py-20 text-center text-sm text-destructive">
          {t("subscriptions.loadError")}
        </p>
      )}

      {!hasAny && !hasFailed && (
        <div className="flex flex-col items-center justify-center gap-3 px-6 py-20 text-center">
          <Package className="size-10 text-muted-foreground" />
          <p className="text-sm text-muted-foreground">{t("subscriptions.empty")}</p>
        </div>
      )}

      {hasAny && (
        <main className="mx-auto max-w-2xl px-4 py-6 space-y-8">
          {pending.length > 0 && (
            <section className="space-y-3">
              <h2 className="text-sm font-medium text-muted-foreground uppercase tracking-wide">
                {t("subscriptions.status.pendingPayment")}
              </h2>
              {pending.map((item) => (
                <SubscriptionCard key={item.id} item={item} />
              ))}
            </section>
          )}
          {active.length > 0 && (
            <section className="space-y-3">
              <h2 className="text-sm font-medium text-muted-foreground uppercase tracking-wide">
                {t("subscriptions.status.active")}
              </h2>
              {active.map((item) => (
                <SubscriptionCard key={item.id} item={item} />
              ))}
            </section>
          )}
          {ended.length > 0 && (
            <section className="space-y-3">
              <h2 className="text-sm font-medium text-muted-foreground uppercase tracking-wide">
                {t("subscriptions.ended")}
              </h2>
              {ended.map((item) => (
                <SubscriptionCard key={item.id} item={item} />
              ))}
            </section>
          )}
        </main>
      )}

      <BottomNav />
    </div>
  )
}
