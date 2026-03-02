package httporder

import (
	logattr "api-gateway/internal/app/middleware/logging"
	ordercmd "api-gateway/internal/application/usecases/order"
	infraerr "api-gateway/internal/delivery/errors"
	"api-gateway/internal/delivery/parsers"
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v4"
)

type OrderHandler struct {
	parser  *parsers.OrderParser
	command *ordercmd.CreateOrderCmd
	log     *slog.Logger
}

func NewOrderHandler(
	parser *parsers.OrderParser,
	command *ordercmd.CreateOrderCmd,
	log *slog.Logger,
) *OrderHandler {
	return &OrderHandler{
		parser:  parser,
		command: command,
		log:     log,
	}
}

func (h OrderHandler) CreateOrder(c echo.Context) error {
	const op = "httporder.CreateOrder"

	req, err := h.parser.ParseOrderCreationRequest(c)
	if err != nil {
		errResp := infraerr.ToErrorResponse(err)
		h.logError(op, errResp)
		return c.JSON(http.StatusBadRequest, errResp)
	}

	resp, err := h.command.CreateOrder(c.Request().Context(), req)
	if err != nil {
		errResp := infraerr.ToErrorResponse(err)
		h.logError(op, errResp)
		return c.JSON(infraerr.ToHTTPCode(err), errResp)
	}

	return c.JSON(http.StatusAccepted, resp)
}

func (h OrderHandler) logError(op string, resp *infraerr.ErrorResponse) {
	args := []any{
		slog.String("op", op),
		slog.String("error", resp.Error),
	}

	if len(resp.Details) > 0 {
		args = append(args, logattr.JSONPretty("details", resp.Details))
	}

	h.log.Error("Order creation failed", args...)
}
