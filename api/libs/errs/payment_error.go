package errs

import "net/http"

var (
	ErrPaymentExternalIDConflict = newErr("PAYMENT_EXTERNAL_ID_CONFLICT", http.StatusConflict)
	ErrUnknownBusinessReason     = newErr("UNKNOWN_BUSINESS_REASON", http.StatusInternalServerError)
	ErrPaymentAlreadyProcessed   = newErr("PAYMENT_ALREADY_PROCESSED", http.StatusConflict)
	ErrNoPaymentMethod           = newErr("NO_PAYMENT_METHOD", http.StatusPaymentRequired)
	ErrPaymentRequiresAction     = newErr("PAYMENT_REQUIRES_ACTION", http.StatusPaymentRequired)
	ErrInvalidWebhookSignature   = newErr("INVALID_WEBHOOK_SIGNATURE", http.StatusUnauthorized)
	ErrMalformedWebhookPayload   = newErr("MALFORMED_WEBHOOK_PAYLOAD", http.StatusBadRequest)
	// ErrPaymentDeclined is a card refused by its issuer: the customer can try another one.
	ErrPaymentDeclined = newErr("PAYMENT_DECLINED", http.StatusPaymentRequired)
	// ErrPaymentAuthenticationRequired is a charge made without the customer that the bank wants authenticated
	// (3DS): only the customer, back on the site, can do it.
	ErrPaymentAuthenticationRequired = newErr("PAYMENT_AUTHENTICATION_REQUIRED", http.StatusPaymentRequired)

	// ErrUnexpectedCharge is money received for no payment: someone has to return it at the provider.
	ErrUnexpectedCharge = newErr("UNEXPECTED_CHARGE", http.StatusInternalServerError)

	ErrStripeCustomerCreateFailed = newErr("STRIPE_CUSTOMER_CREATE_FAILED", http.StatusBadGateway)
	ErrStripePaymentCreateFailed  = newErr("STRIPE_PAYMENT_CREATE_FAILED", http.StatusBadGateway)
	ErrStripePaymentConfirmFailed = newErr("STRIPE_PAYMENT_CONFIRM_FAILED", http.StatusBadGateway)
	ErrStripeCardSetupFailed      = newErr("STRIPE_CARD_SETUP_FAILED", http.StatusBadGateway)
	ErrStripeCardReadFailed       = newErr("STRIPE_CARD_READ_FAILED", http.StatusBadGateway)

	// The payment profile (payment.payment_profiles): the customer at the provider and their saved card.
	ErrPaymentProfileReadFailed = newErr("PAYMENT_PROFILE_READ_FAILED", http.StatusInternalServerError)
	ErrPaymentProfileSaveFailed = newErr("PAYMENT_PROFILE_SAVE_FAILED", http.StatusInternalServerError)
)
