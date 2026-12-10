package errs

import (
	"fmt"
	"net/http"
)

var (
	ErrDuplicateProduct                = newErr("DUPLICATE_PRODUCT", http.StatusBadRequest)
	ErrDuplicateDeliveryWeekday        = newErr("DUPLICATE_DELIVERY_WEEKDAY", http.StatusBadRequest)
	ErrInvalidDeliveryDays             = newErr("INVALID_DELIVERY_DAYS", http.StatusBadRequest)
	ErrTenantSubscriptionNotConfigured = newErr("TENANT_SUBSCRIPTION_NOT_CONFIGURED", http.StatusInternalServerError)
	ErrSubscriptionNotFound            = newErr("SUBSCRIPTION_NOT_FOUND", http.StatusNotFound)

	// ErrSubscriptionNotPayable is a subscription in a status that takes no payment, neither pending nor paid.
	ErrSubscriptionNotPayable = newErr("SUBSCRIPTION_NOT_PAYABLE", http.StatusConflict)

	// ErrInvalidCheckoutKey is a key that is not a UUIDv7 or whose time is too far from now.
	ErrInvalidCheckoutKey = newErr("INVALID_CHECKOUT_KEY", http.StatusBadRequest)
	// ErrCheckoutKeyConflict is a key another purchase already used: the client retries with a new one.
	ErrCheckoutKeyConflict = newErr("CHECKOUT_KEY_CONFLICT", http.StatusConflict)
	// ErrCheckoutKeyUsed is a purchase whose checkout key another subscription already holds: a retry, a double
	// click that arrived second, or someone else's key. The create use case finds out which, so it never reaches
	// the client.
	ErrCheckoutKeyUsed = newErr("CHECKOUT_KEY_USED", http.StatusConflict)

	// Internal failures, one per operation.

	ErrSubscriptionItemsInvalid = newErr("SUBSCRIPTION_ITEMS_INVALID", http.StatusInternalServerError)
	ErrTenantTimezoneInvalid    = newErr("TENANT_TIMEZONE_INVALID", http.StatusInternalServerError)
	ErrSubscriptionCreateFailed = newErr("SUBSCRIPTION_CREATE_FAILED", http.StatusInternalServerError)
	ErrSubscriptionReadFailed   = newErr("SUBSCRIPTION_READ_FAILED", http.StatusInternalServerError)
	ErrSubscriptionListFailed   = newErr("SUBSCRIPTION_LIST_FAILED", http.StatusInternalServerError)
	ErrSchedulableListFailed    = newErr("SCHEDULABLE_SUBSCRIPTIONS_LIST_FAILED", http.StatusInternalServerError)
	ErrSubscriptionLockFailed   = newErr("SUBSCRIPTION_LOCK_FAILED", http.StatusInternalServerError)
	ErrSubscriptionChangeFailed = newErr("SUBSCRIPTION_CHANGE_FAILED", http.StatusInternalServerError)
	ErrConfigReadFailed         = newErr("SUBSCRIPTION_CONFIG_READ_FAILED", http.StatusInternalServerError)
	ErrConfigSaveFailed         = newErr("SUBSCRIPTION_CONFIG_SAVE_FAILED", http.StatusInternalServerError)
	ErrDeliveryReadFailed       = newErr("SUBSCRIPTION_DELIVERY_READ_FAILED", http.StatusInternalServerError)
	ErrDeliveryChangeFailed     = newErr("SUBSCRIPTION_DELIVERY_CHANGE_FAILED", http.StatusInternalServerError)

	// The charge queue's two writes: taking the due charges, and writing how they went.
	ErrSubscriptionChargeClaimFailed  = newErr("SUBSCRIPTION_CHARGE_CLAIM_FAILED", http.StatusInternalServerError)
	ErrSubscriptionChargeRecordFailed = newErr("SUBSCRIPTION_CHARGE_RECORD_FAILED", http.StatusInternalServerError)
)

func DuplicateProduct(productID string) *ApiError {
	e := *ErrDuplicateProduct
	e.Code = ErrDuplicateProduct.Code
	e.FullCode = fmt.Sprintf("%s__%s", e.Code, productID)

	// allow errors.Is
	e.err = ErrDuplicateProduct

	return &e
}

func DuplicateDeliveryWeekday(weekday uint8) *ApiError {
	e := *ErrDuplicateDeliveryWeekday
	e.Code = ErrDuplicateDeliveryWeekday.Code
	e.FullCode = fmt.Sprintf("%s__%d", e.Code, weekday)

	// allow errors.Is
	e.err = ErrDuplicateDeliveryWeekday

	return &e
}
