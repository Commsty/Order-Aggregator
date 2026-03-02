package idempmw

import (
	"github.com/labstack/echo/v4"
)

func ExtractIdempotencyKey() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			idempKey := c.Request().Header.Get("Idempotency-Key")
			if idempKey == "" {
				return next(c)
			}

			c.Set("idempotency_key", idempKey)

			return next(c)
		}
	}
}
