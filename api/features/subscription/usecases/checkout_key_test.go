//nolint:testpackage // validateCheckoutKey is not exported
package usecases

import (
	"testing"
	"time"

	"github.com/Rabi-IT/rabi-food-core/libs/errs"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func Test_ValidateCheckoutKey(t *testing.T) {
	key := uuid.Must(uuid.NewV7())
	createdAt := time.Unix(key.Time().UnixTime())

	tests := []struct {
		name  string
		key   string
		now   time.Time
		valid bool
	}{
		{"created now", key.String(), createdAt, true},
		{"checkout open for hours", key.String(), createdAt.Add(checkoutKeyWindow), true},
		{"checkout open for too long", key.String(), createdAt.Add(checkoutKeyWindow + time.Second), false},
		{"client's clock hours ahead", key.String(), createdAt.Add(-checkoutKeyWindow), true},
		{"client's clock too far ahead", key.String(), createdAt.Add(-checkoutKeyWindow - time.Second), false},
		{"random UUID", uuid.NewString(), createdAt, false},
		{"not a UUID", "abc", createdAt, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateCheckoutKey(tt.key, tt.now)
			if tt.valid {
				require.NoError(t, err)

				return
			}
			require.ErrorIs(t, err, errs.ErrInvalidCheckoutKey)
		})
	}
}
