package authmw

import (
	"encoding/base64"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"

	logattr "api-gateway/internal/app/middleware/logging"
	infraerr "api-gateway/internal/delivery/errors"

	"github.com/labstack/echo/v4"
)

// expected data in access token
type tokenClaims struct {
	UserID string `json:"user_id"`
}

func ExtractUserID(log *slog.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				return next(c)
			}

			const bearerPrefix = "Bearer "
			if !strings.HasPrefix(authHeader, bearerPrefix) {
				errResp := infraerr.ToErrorResponse(infraerr.ErrInvalidAuthHeaderFormat)
				log.Error("Auth middleware check failed", logattr.JSONPretty("error", errResp))
				return c.JSON(http.StatusUnauthorized, errResp)
			}

			rawToken := strings.TrimPrefix(authHeader, bearerPrefix)
			parts := strings.Split(rawToken, ".")
			if len(parts) < 2 {
				errResp := infraerr.ToErrorResponse(infraerr.ErrInvalidTokenFormat)
				log.Error("Auth middleware check failed", logattr.JSONPretty("error", errResp))
				return c.JSON(http.StatusUnauthorized, errResp)
			}

			payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
			if err != nil {
				errResp := infraerr.ToErrorResponse(infraerr.ErrDamagedTokenPayload)
				log.Error("Auth middleware check failed", logattr.JSONPretty("error", errResp))
				return c.JSON(http.StatusUnauthorized, errResp)
			}

			var claims tokenClaims
			if err := json.Unmarshal(payloadBytes, &claims); err != nil {
				errResp := infraerr.ToErrorResponse(infraerr.ErrTokenPayloadParseFailed)
				log.Error("Auth middleware check failed", logattr.JSONPretty("error", errResp))
				return c.JSON(http.StatusUnauthorized, errResp)
			}

			if claims.UserID == "" {
				errResp := infraerr.ToErrorResponse(infraerr.ErrEmptyUserID)
				log.Error("Auth middleware check failed", logattr.JSONPretty("error", errResp))
				return c.JSON(http.StatusUnauthorized, errResp)
			}

			c.Set("user_id", claims.UserID)

			return next(c)
		}
	}
}
