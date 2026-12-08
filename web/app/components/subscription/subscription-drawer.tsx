import { useEffect, useMemo, useRef, useState } from "react"
import { uuidv7 } from "uuidv7"
import type { SavedCard } from "./types"
import { useFetcher } from "react-router"
import { loadStripe } from "@stripe/stripe-js"
import { Elements } from "@stripe/react-stripe-js"
import { useTranslation } from "react-i18next"
import { Sheet, SheetContent } from "~/components/ui/sheet"
import { cn } from "~/lib/utils"
import { useWizard } from "./use-wizard"
import { StepProducts } from "./step-products"
import { StepBasket } from "./step-basket"
import { StepDelivery } from "./step-delivery"
import { StepPlan } from "./step-plan"
import { StepUser } from "./step-user"
import { StepAddress } from "./step-address"
import { StepConfirm } from "./step-confirm"
import { StepPayment } from "./step-payment"
import type { Product, SubscriptionConfig, UserProfile } from "./types"
import { calculatePricing } from "./pricing"

type OtpActionResult =
  | { intent: "send-otp"; ok: true }
  | { intent: "verify-otp"; ok: true }
  | { intent: "get-profile"; ok: true; profile: UserProfile }
  | { intent: "get-payment-profile"; ok: true; hasPaymentMethod: boolean; card?: SavedCard }
  | { intent: "save-address"; ok: true }
  | { intent: string; error: string }

type SubscribeAndChargeResult =
  | { ok: true }
  | { ok: true; requiresAction: true; clientSecret: string }
  | { error: string }

const STEP_LABELS = {
  1: "subscription.drawer.steps.products",
  2: "subscription.drawer.steps.basket",
  3: "subscription.drawer.steps.delivery",
  4: "subscription.drawer.steps.plan",
  5: "subscription.drawer.steps.identity",
  6: "subscription.drawer.steps.address",
  summary: "subscription.drawer.steps.summary",
  payment: "subscription.drawer.steps.payment",
} as const

const NUMERIC_STEPS = [1, 2, 3, 4, 5, 6] as const

// Returned by the /subscribe action when the session expired and could not be renewed server-side
const UNAUTHENTICATED = "UNAUTHENTICATED"

// Another user already used the checkout key.
const CHECKOUT_KEY_CONFLICT = "CHECKOUT_KEY_CONFLICT"
// The API only accepts keys created in the last few hours.
const INVALID_CHECKOUT_KEY = "INVALID_CHECKOUT_KEY"
const FIRST_ATTEMPT = 1

const CHECKOUT_ERROR_MESSAGES: Readonly<Record<string, string>> = {
  PAYMENT_DECLINED: "payment.declined",
  PAYMENT_ALREADY_PROCESSED: "payment.alreadyProcessed",
  [INVALID_CHECKOUT_KEY]: "payment.checkoutExpired",
}

function isUnauthenticated(result: unknown): boolean {
  return typeof result === "object" && result !== null && "error" in result && result.error === UNAUTHENTICATED
}

type Props = {
  readonly open: boolean
  readonly onClose: () => void
  readonly initialProductId?: string | null
  readonly products: readonly Product[]
  readonly config: SubscriptionConfig | null
  readonly isLoggedIn: boolean
  readonly stripePublishableKey: string
}

export default function SubscriptionDrawer({ open, onClose, initialProductId, products, config, isLoggedIn: initialIsLoggedIn, stripePublishableKey }: Props) {
  const { t } = useTranslation()

  const otpFetcher = useFetcher<OtpActionResult>()
  const addressFetcher = useFetcher<OtpActionResult>()
  const profileFetcher = useFetcher<OtpActionResult>()
  const paymentProfileFetcher = useFetcher<OtpActionResult>()
  const checkoutFetcher = useFetcher<SubscribeAndChargeResult>()

  const { step, setStep, data, setData, reset } = useWizard()
  const checkoutKeyRef = useRef<string | null>(null)
  const checkoutCartSnapshotRef = useRef<string | null>(null)
  const checkoutAttemptsRef = useRef(0)
  const paymentTokenRef = useRef("")
  const isCheckoutInFlightRef = useRef(false)
  const hasReplacedCheckoutKeyRef = useRef(false)
  const [otpSubStep, setOtpSubStep] = useState<"identity" | "code">("identity")
  const [forcedUserMode, setForcedUserMode] = useState<"new" | "existing" | undefined>(undefined)
  const [successVisible, setSuccessVisible] = useState(false)
  const [hasPaymentMethod, setHasPaymentMethod] = useState<boolean | null>(null)
  const [savedCard, setSavedCard] = useState<SavedCard | null>(null)
  const [checkoutError, setCheckoutError] = useState<string | undefined>(undefined)
  const [threeDSClientSecret, setThreeDSClientSecret] = useState<string | null>(null)
  const [isLoggedIn, setIsLoggedIn] = useState(initialIsLoggedIn)

  const stripePromise = useMemo(
    () => (stripePublishableKey ? loadStripe(stripePublishableKey) : null),
    [stripePublishableKey],
  )

  const totalAmount = useMemo(
    () => calculatePricing(data.items, products, data.totalCycles, config?.discountRules ?? []).totalAmount,
    [data.items, data.totalCycles, products, config],
  )

  useEffect(() => {
    if (!open || !initialProductId) return
    setData({ items: [{ productId: initialProductId, quantity: 1 }] })
    setStep(2)
  }, [open, initialProductId]) // eslint-disable-line react-hooks/exhaustive-deps

  useEffect(() => {
    setIsLoggedIn(initialIsLoggedIn)
  }, [initialIsLoggedIn])

  useEffect(() => {
    if (open) return
    reset()
    setSuccessVisible(false)
    setOtpSubStep("identity")
    setHasPaymentMethod(null)
    setSavedCard(null)
    setCheckoutError(undefined)
    setThreeDSClientSecret(null)
    checkoutKeyRef.current = null
    checkoutCartSnapshotRef.current = null
  }, [open]) // eslint-disable-line react-hooks/exhaustive-deps

  useEffect(() => {
    if (!otpFetcher.data || !("ok" in otpFetcher.data)) return
    if (otpFetcher.data.intent === "send-otp") {
      setOtpSubStep("code")
    }
    if (otpFetcher.data.intent === "verify-otp") {
      setForcedUserMode(undefined)
      setIsLoggedIn(true)
      setStep(6)
    }
  }, [otpFetcher.data]) // eslint-disable-line react-hooks/exhaustive-deps

  const prevStep6 = useRef(false)
  useEffect(() => {
    if (step !== 6 || prevStep6.current) {
      if (step !== 6) prevStep6.current = false
      return
    }
    prevStep6.current = true
    profileFetcher.submit(
      { intent: "get-profile" },
      { method: "post", action: "/subscribe", encType: "application/json" },
    )
  }, [step]) // eslint-disable-line react-hooks/exhaustive-deps

  const existingProfile =
    profileFetcher.data && "ok" in profileFetcher.data && profileFetcher.data.intent === "get-profile"
      ? profileFetcher.data.profile
      : null

  useEffect(() => {
    if (!existingProfile?.street.trim()) return
    setData({
      user: { ...data.user, phone: existingProfile.phone },
      address: {
        street: existingProfile.street,
        complement: existingProfile.complement,
        neighborhood: existingProfile.neighborhood,
        city: existingProfile.city,
        state: existingProfile.state,
        zip: existingProfile.zip,
      },
    })
  }, [profileFetcher.data]) // eslint-disable-line react-hooks/exhaustive-deps

  useEffect(() => {
    if (
      addressFetcher.data &&
      "ok" in addressFetcher.data &&
      addressFetcher.data.intent === "save-address"
    ) {
      setStep("summary")
      ensureCheckoutKey()
      paymentProfileFetcher.submit(
        { intent: "get-payment-profile" },
        { method: "post", action: "/subscribe", encType: "application/json" },
      )
    }
  }, [addressFetcher.data]) // eslint-disable-line react-hooks/exhaustive-deps

  useEffect(() => {
    if (
      paymentProfileFetcher.data &&
      "ok" in paymentProfileFetcher.data &&
      paymentProfileFetcher.data.intent === "get-payment-profile"
    ) {
      setHasPaymentMethod(paymentProfileFetcher.data.hasPaymentMethod)
      setSavedCard(paymentProfileFetcher.data.card ?? null)
    }
  }, [paymentProfileFetcher.data]) // eslint-disable-line react-hooks/exhaustive-deps

  const isSubmitting = checkoutFetcher.state !== "idle" || threeDSClientSecret !== null
  useEffect(() => {
    if (!isSubmitting) isCheckoutInFlightRef.current = false
  }, [isSubmitting])

  // The purchase is kept after a decline: the same checkout key is paid with another card.
  function askForAnotherCard(message: string) {
    setCheckoutError(message)
    setStep("payment")
  }

  const checkoutResult = checkoutFetcher.data as SubscribeAndChargeResult | undefined
  useEffect(() => {
    if (!checkoutResult) return
    if ("error" in checkoutResult) {
      // An expired key already sent may have bought something: replacing it could buy the same cart twice.
      const isUnusedKeyExpired =
        checkoutResult.error === INVALID_CHECKOUT_KEY && checkoutAttemptsRef.current === FIRST_ATTEMPT
      const canReplaceKey = checkoutResult.error === CHECKOUT_KEY_CONFLICT || isUnusedKeyExpired
      if (canReplaceKey && !hasReplacedCheckoutKeyRef.current) {
        hasReplacedCheckoutKeyRef.current = true
        checkoutKeyRef.current = null
        submitCheckout()
        return
      }
      const message = t(CHECKOUT_ERROR_MESSAGES[checkoutResult.error] ?? "payment.errorGeneric")
      if (checkoutResult.error === "PAYMENT_DECLINED") {
        askForAnotherCard(message)
        return
      }
      setCheckoutError(message)
      return
    }
    if ("requiresAction" in checkoutResult && checkoutResult.requiresAction) {
      setThreeDSClientSecret(checkoutResult.clientSecret)
      return
    }
    if ("ok" in checkoutResult && checkoutResult.ok) {
      setSuccessVisible(true)
    }
  }, [checkoutResult]) // eslint-disable-line react-hooks/exhaustive-deps

  // Handle 3DS challenge — runs outside of Elements since stripe is accessed via the promise directly
  useEffect(() => {
    if (!threeDSClientSecret || !stripePromise) return

    stripePromise
      .then(async (stripe) => {
        if (!stripe) {
          setThreeDSClientSecret(null)
          setCheckoutError(t("payment.errorGeneric"))
          return
        }
        const { error } = await stripe.handleNextAction({ clientSecret: threeDSClientSecret })
        setThreeDSClientSecret(null)
        if (error) {
          askForAnotherCard(error.message ?? t("payment.declined"))
        } else {
          setSuccessVisible(true)
        }
      })
      .catch(() => {
        setThreeDSClientSecret(null)
        setCheckoutError(t("payment.errorGeneric"))
      })
  }, [threeDSClientSecret, stripePromise]) // eslint-disable-line react-hooks/exhaustive-deps

  function requireSignIn() {
    // A kept result would send the customer back to sign in again as soon as another request finishes.
    void Promise.all([profileFetcher, addressFetcher, paymentProfileFetcher, checkoutFetcher].map((f) => f.reset()))
    setIsLoggedIn(false)
    setCheckoutError(undefined)
    setForcedUserMode("existing")
    setOtpSubStep("identity")
    setStep(5)
  }

  useEffect(() => {
    const results = [profileFetcher.data, addressFetcher.data, paymentProfileFetcher.data, checkoutFetcher.data]
    if (!results.some(isUnauthenticated)) return
    requireSignIn()
  }, [profileFetcher.data, addressFetcher.data, paymentProfileFetcher.data, checkoutFetcher.data]) // eslint-disable-line react-hooks/exhaustive-deps

  function handleSendOtp(name: string, email: string, phone: string) {
    otpFetcher.submit(
      { intent: "send-otp", name, email, phone },
      { method: "post", action: "/subscribe", encType: "application/json" },
    )
  }

  function handleVerifyOtp(email: string, code: string) {
    otpFetcher.submit(
      { intent: "verify-otp", email, code },
      { method: "post", action: "/subscribe", encType: "application/json" },
    )
  }

  function handleSaveAddress() {
    addressFetcher.submit(
      { intent: "save-address", phone: data.user.phone, ...data.address },
      { method: "post", action: "/subscribe", encType: "application/json" },
    )
  }

  // One key per purchase: every attempt to pay for the same cart sends the same key, so it is never bought twice.
  function ensureCheckoutKey(): string {
    const cartSnapshot = JSON.stringify({ items: data.items, deliveryDays: data.deliveryDays, totalCycles: data.totalCycles })
    if (checkoutKeyRef.current === null || checkoutCartSnapshotRef.current !== cartSnapshot) {
      checkoutKeyRef.current = uuidv7()
      checkoutAttemptsRef.current = 0
      checkoutCartSnapshotRef.current = cartSnapshot
    }
    return checkoutKeyRef.current
  }

  function handleCheckout(paymentToken: string) {
    if (isCheckoutInFlightRef.current) return
    setCheckoutError(undefined)
    hasReplacedCheckoutKeyRef.current = false
    paymentTokenRef.current = paymentToken
    submitCheckout()
  }

  function submitCheckout() {
    isCheckoutInFlightRef.current = true
    const checkoutKey = ensureCheckoutKey()
    checkoutAttemptsRef.current += 1
    checkoutFetcher.submit(
      {
        intent: "subscribe-and-charge",
        checkoutKey,
        paymentToken: paymentTokenRef.current,
        items: data.items,
        deliveryDays: data.deliveryDays,
        totalCycles: data.totalCycles,
      // useFetcher.submit requires Record<string, string> but we need nested objects for JSON — cast is safe here
      } as unknown as Record<string, string>,
      { method: "post", action: "/subscribe", encType: "application/json", defaultShouldRevalidate: false },
    )
  }

  // The step may show a selected plan the customer never clicked.
  function handlePlanChosen() {
    setData({ totalCycles: Math.max(data.totalCycles, data.deliveryDays.length) })
    setStep(isLoggedIn ? 6 : 5)
  }

  function handleConfirmFromSummary() {
    if (hasPaymentMethod) {
      // Without a token the API charges the saved card.
      handleCheckout("")
      return
    }
    setStep("payment")
  }

  function handlePayWithNewCard() {
    setCheckoutError(undefined)
    setStep("payment")
  }

  function renderStepCaption() {
    if (!currentStepNumber) return t("subscription.drawer.steps.summary")
    return t("subscription.drawer.stepProgress", { step: currentStepNumber, total: NUMERIC_STEPS.length })
  }

  function handleBack() {
    if (step === "summary") return setStep(6)
    if (step === "payment") return setStep("summary")
    if (step === 2) return setStep(1)
    if (step === 3) return setStep(2)
    if (step === 4) return setStep(3)
    if (step === 5 && otpSubStep === "code") return setOtpSubStep("identity")
    if (step === 5) return setStep(4)
    if (step === 6) return setStep(4)
  }

  function renderBackButton() {
    if (step === 1) return null
    return (
      <button
        type="button"
        onClick={handleBack}
        className="text-sm text-muted-foreground hover:text-foreground transition-colors"
      >
        ←
      </button>
    )
  }

  const isConfirmStep = step === "summary"
  const isPaymentStep = step === "payment"
  const isSheetHidden = isConfirmStep || isPaymentStep || successVisible

  const currentStepNumber = step === "summary" || step === "payment" ? null : (step as number)
  const stepLabel = STEP_LABELS[step as keyof typeof STEP_LABELS]

  return (
    <>
      <Sheet open={open && !isSheetHidden} onOpenChange={(isOpen) => { if (!isOpen) onClose() }}>
        <SheetContent side="right" showCloseButton={false} className="w-full sm:max-w-md p-0 overflow-hidden">
          <div className="flex-1 flex flex-col min-h-0">
            <header className="shrink-0 border-b px-4 py-3">
              <div className="flex items-center gap-3">
                {renderBackButton()}

                <div className="flex-1 min-w-0">
                  <p className="text-xs text-muted-foreground">{renderStepCaption()}</p>
                  <p className="text-sm font-medium truncate">{t(stepLabel)}</p>
                </div>

                <button
                  type="button"
                  onClick={onClose}
                  className="shrink-0 text-muted-foreground hover:text-foreground transition-colors text-lg leading-none"
                >
                  ✕
                </button>
              </div>

              {currentStepNumber && (
                <div className="mt-2 flex gap-1">
                  {NUMERIC_STEPS.map((s) => (
                    <div
                      key={s}
                      className={cn(
                        "h-1 flex-1 rounded-full transition-colors",
                        s <= currentStepNumber ? "bg-primary" : "bg-muted"
                      )}
                    />
                  ))}
                </div>
              )}
            </header>

            {!config?.isOpen && (
              <div className="mx-4 mt-4 shrink-0 rounded-xl border border-destructive/30 bg-destructive/5 p-4 text-center">
                <p className="text-sm text-destructive">{t("subscription.drawer.closed")}</p>
              </div>
            )}

            <div className="flex-1 min-h-0 overflow-y-auto px-4 py-6">
              {step === 1 && (
                <StepProducts
                  products={products}
                  items={data.items}
                  onChange={(items) => setData({ items })}
                  onNext={() => setStep(2)}
                />
              )}

              {step === 2 && (
                <StepBasket
                  products={products}
                  items={data.items}
                  onChange={(items) => setData({ items })}
                  onNext={() => setStep(3)}
                />
              )}

              {step === 3 && (
                <StepDelivery
                  deliveryDays={data.deliveryDays}
                  orderLeadMinutes={config?.orderLeadMinutes ?? 0}
                  onChange={(deliveryDays) => setData({ deliveryDays: [...deliveryDays] })}
                  onNext={() => setStep(4)}
                />
              )}

              {step === 4 && (
                <StepPlan
                  products={products}
                  items={data.items}
                  totalCycles={Math.max(data.totalCycles, data.deliveryDays.length)}
                  minCycles={data.deliveryDays.length}
                  deliveryWeekdays={data.deliveryDays.map((d) => d.weekday)}
                  cycleDiscountRules={config?.discountRules ?? []}
                  onChange={(totalCycles) => setData({ totalCycles })}
                  onNext={handlePlanChosen}
                />
              )}

              {step === 5 && (
                <StepUser
                  user={data.user}
                  subStep={otpSubStep}
                  initialMode={forcedUserMode}
                  existingIdentity={data.user.name || data.user.email || undefined}
                  onContinueAsExisting={isLoggedIn ? () => setStep(6) : undefined}
                  onChange={(user) => setData({ user })}
                  onSendOtp={handleSendOtp}
                  onVerifyOtp={handleVerifyOtp}
                  onResetOtp={() => setOtpSubStep("identity")}
                  isSending={otpFetcher.state !== "idle"}
                  isVerifying={false}
                  otpError={otpFetcher.data && "error" in otpFetcher.data ? otpFetcher.data.error : undefined}
                />
              )}

              {step === 6 && (
                <StepAddress
                  phone={data.user.phone}
                  address={data.address}
                  existingProfile={existingProfile}
                  isLoadingProfile={profileFetcher.state !== "idle"}
                  onChangePhone={(phone) => setData({ user: { ...data.user, phone } })}
                  onChangeAddress={(address) => setData({ address })}
                  onNext={handleSaveAddress}
                  onChangeIdentity={() => setStep(5)}
                  isSaving={addressFetcher.state !== "idle"}
                  saveError={addressFetcher.data && "error" in addressFetcher.data ? addressFetcher.data.error : undefined}
                />
              )}
            </div>
          </div>
        </SheetContent>
      </Sheet>

      {open && isConfirmStep && !successVisible && (
        <StepConfirm
          data={data}
          products={products}
          cycleDiscountRules={config?.discountRules ?? []}
          savedCard={savedCard}
          error={checkoutError}
          isSubmitting={isSubmitting}
          onConfirm={handleConfirmFromSummary}
          onPayWithNewCard={handlePayWithNewCard}
          onBack={() => setStep(6)}
        />
      )}

      {open && isPaymentStep && !successVisible && stripePromise && (
        <Elements
          stripe={stripePromise}
          options={{
            mode: "payment",
            amount: totalAmount,
            currency: "brl",
            locale: "pt-BR",
            setup_future_usage: "off_session",
            appearance: { theme: "flat", variables: { borderRadius: "12px", fontSizeBase: "16px" } },
          }}
        >
          <StepPayment
            isProcessing={isSubmitting}
            error={checkoutError}
            onSuccess={handleCheckout}
            onBack={() => setStep("summary")}
          />
        </Elements>
      )}

      {open && isSubmitting && !successVisible && (isConfirmStep || isPaymentStep) && (
        <div className="fixed inset-0 z-60 bg-background flex flex-col items-center justify-center px-6 text-center animate-in fade-in-0 duration-200">
          <div className="text-4xl mb-6 animate-pulse">⏳</div>
          <p className="text-lg font-medium mb-2">{t("payment.processing")}</p>
          <p className="text-sm text-muted-foreground">{t("payment.processingHint")}</p>
        </div>
      )}

      {open && successVisible && (
        <div className="fixed inset-0 z-50 bg-background flex flex-col items-center justify-center px-6 text-center animate-in fade-in-0 duration-200">
          <div className="text-5xl mb-4">🎉</div>
          <h1 className="text-2xl font-bold mb-2">{t("subscription.drawer.success.title")}</h1>
          <p className="text-muted-foreground mb-8">{t("subscription.drawer.success.description")}</p>
          <button
            type="button"
            onClick={onClose}
            className="text-sm text-primary font-medium hover:underline"
          >
            {t("subscription.drawer.success.close")}
          </button>
        </div>
      )}
    </>
  )
}
