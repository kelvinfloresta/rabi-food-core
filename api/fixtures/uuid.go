package fixtures

import (
	"time"

	"github.com/google/uuid"
)

// UUIDv7At builds a UUIDv7 created at the given time.
func UUIDv7At(at time.Time) string {
	id := uuid.Must(uuid.NewV7())
	millis := at.UnixMilli()
	for index := range 6 { //nolint:mnd
		id[index] = byte(millis >> (8 * (5 - index))) //nolint:mnd
	}

	return id.String()
}
