package httpcafe

import (
	cafedto "api-gateway/internal/application/dto/cafe"
	clients "api-gateway/internal/infrastructure/clients/menu-service"
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v4"
)

type CafeHandler struct {
	client *clients.MenuClient
	log    *slog.Logger
}

func NewCafeHandler(
	client *clients.MenuClient,
	log *slog.Logger,
) *CafeHandler {
	return &CafeHandler{
		client: client,
		log:    log,
	}
}

func (h CafeHandler) CreateCafe(c echo.Context) error {
	const op = "httpctrl.CreateCafe"

	req := cafedto.CafeCreationRequest{}

	if err := c.Bind(&req); err != nil {
		h.log.Error("op", op,
			slog.String("error", err.Error()))
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "incorrect request structure",
		})
	}

	resp, err := h.client.CreateCafe(&req)
	if err != nil {
		h.log.Error("op", op,
			slog.String("error", err.Error()))
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "internal server error",
		})
	}

	return c.JSON(http.StatusCreated, resp)
}
