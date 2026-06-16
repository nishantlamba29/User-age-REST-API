package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

// RequestLogger is a middleware that logs every incoming HTTP request.
//
// What is middleware?
//   - Middleware is code that runs BEFORE (or after) your route handler.
//   - It's like a security guard at a building entrance — every request passes through it.
//   - Common uses: logging, authentication, CORS, rate limiting.
//
// How it works:
//   1. Request comes in → middleware logs the request details.
//   2. Middleware calls c.Next() → passes the request to the actual route handler.
//   3. Route handler processes the request and sends a response.
//   4. Middleware logs how long it all took.
func RequestLogger(logger *zap.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Record the time when the request started.
		start := time.Now()

		// c.Next() passes the request to the next handler in the chain.
		// This is where the actual route handler runs.
		err := c.Next()

		// After the handler finishes, log the request details.
		logger.Info("request",
			zap.String("method", c.Method()),       // GET, POST, PUT, DELETE
			zap.String("path", c.Path()),            // /users, /users/1
			zap.Int("status", c.Response().StatusCode()), // 200, 201, 404, etc.
			zap.Duration("latency", time.Since(start)),   // How long the request took
		)

		return err
	}
}
