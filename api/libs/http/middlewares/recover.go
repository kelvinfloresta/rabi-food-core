package middlewares

import (
	"fmt"
	"runtime/debug"

	"github.com/gofiber/fiber/v2"
)

// Recover turns a panic into a returned error, so one request fails with a 500 instead of the process
// crashing with every request in flight. It runs inside Logging: the request's log line carries the panic
// and its stack in exception.message, while the client gets only INTERNAL_ERROR (the response never
// includes the error text).
func Recover(c *fiber.Ctx) (err error) {
	defer func() {
		r := recover()
		if r == nil {
			return
		}

		// A panic with an error keeps it in the chain, so its code and database cause still reach the log.
		if cause, ok := r.(error); ok {
			err = fmt.Errorf("panic: %w\n%s", cause, debug.Stack())

			return
		}

		err = fmt.Errorf("panic: %v\n%s", r, debug.Stack())
	}()

	return c.Next()
}
