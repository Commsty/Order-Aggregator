package metamw

import (
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"google.golang.org/grpc/metadata"
)

func NewMetaSetter() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			req := c.Request()
			reqID := uuid.New().String()

			grpcCtx := metadata.NewOutgoingContext(
				req.Context(),
				metadata.Pairs("request_id", reqID),
			)

			c.SetRequest(req.WithContext(grpcCtx))

			req.Header.Set(echo.HeaderXRequestID, reqID)

			err := next(c)
			return err
		}
	}
}
