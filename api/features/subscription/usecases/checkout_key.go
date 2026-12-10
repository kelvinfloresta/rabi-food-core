package usecases

import (
	"fmt"
	"time"

	"github.com/Rabi-IT/rabi-food-core/libs/errs"

	"github.com/google/uuid"
)

const checkoutKeyVersion = 7

// checkoutKeyWindow is how far from now, either way, a key may have been created. It only keeps new keys near
// the end of the unique index, so the B-tree appends instead of splitting pages in the middle. It is not a
// business deadline: its size does not matter as long as the keys stay recent, and it is wide enough for a
// client's clock ahead of the server's and for a checkout page left open for hours.
const checkoutKeyWindow = 6 * time.Hour

// validateCheckoutKey accepts only keys created around now: their index then grows at its end.
func validateCheckoutKey(key string, now time.Time) error {
	id, err := uuid.Parse(key)
	if err != nil {
		return fmt.Errorf("%w: %w", errs.ErrInvalidCheckoutKey, err)
	}

	if id.Version() != checkoutKeyVersion {
		return fmt.Errorf("%w: version %d", errs.ErrInvalidCheckoutKey, id.Version())
	}

	createdAt := time.Unix(id.Time().UnixTime())
	if createdAt.After(now.Add(checkoutKeyWindow)) || createdAt.Before(now.Add(-checkoutKeyWindow)) {
		return fmt.Errorf("%w: created at %s", errs.ErrInvalidCheckoutKey, createdAt.UTC())
	}

	return nil
}
