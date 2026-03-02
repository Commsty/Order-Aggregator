package logmw

import (
	"log/slog"

	"github.com/labstack/echo/v4"
)

func NewLogger(log *slog.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			req := c.Request()
			res := c.Response()
			reqID := extractRequestID(c)

			err := next(c)
			log.Info("Request", JSONPretty("request", struct {
				RequestID string `json:"request_id"`
				Method    string `json:"method"`
				Endpoint  string `json:"endpoint"`
				Status    int    `json:"status"`
				IP        string `json:"ip"`
			}{
				RequestID: reqID,
				Method:    req.Method,
				Endpoint:  req.URL.Path,
				Status:    res.Status,
				IP:        req.RemoteAddr,
			}))
			return err
		}
	}
}

func extractRequestID(c echo.Context) string {
	if headers := c.Request().Header[echo.HeaderXRequestID]; len(headers) > 0 {
		return headers[0]
	}

	return "empty_request_id"
}
