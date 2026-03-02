package timeoutmw

import (
	"api-gateway/config"
	infraerr "api-gateway/internal/delivery/errors"
	"context"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
)

func Timeout(cfg *config.AppConfiguration) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			ctx := c.Request().Context()

			if clientDeadline, ok := ctx.Deadline(); ok {
				timeLeft := time.Until(clientDeadline)

				if timeLeft < cfg.App.Timeout.Minimal {
					return c.JSON(http.StatusRequestTimeout,
						infraerr.ToErrorResponse(infraerr.ErrTimeoutTooShort))
				}

				serverTimeout := timeLeft - cfg.App.Timeout.Buffer
				if serverTimeout <= 0 {
					return c.JSON(http.StatusRequestTimeout,
						infraerr.ToErrorResponse(infraerr.ErrTimeoutTooShort))
				}

				newCtx, cancel := context.WithTimeout(ctx, serverTimeout)
				defer cancel()

				c.SetRequest(c.Request().WithContext(newCtx))
			} else {
				newCtx, cancel := context.WithTimeout(ctx, cfg.App.Timeout.Default)
				defer cancel()

				c.SetRequest(c.Request().WithContext(newCtx))
			}

			return next(c)
		}
	}
}
