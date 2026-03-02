package httpmenu

import (
	menusrv "api-gateway/internal/infrastructure/clients/menu-service"
	"log/slog"
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type CategoryHandler struct {
	client *menusrv.MenuClient
	log    *slog.Logger
}

func NewCategoryHandler(
	client *menusrv.MenuClient,
	log *slog.Logger,
) *CategoryHandler {
	return &CategoryHandler{
		client: client,
		log:    log,
	}
}

func (h CategoryHandler) Categories(c echo.Context) error {
	const op = "httpctrl.Categories"

	var cafeID uuid.UUID
	var err error
	if cafeID, err = uuid.Parse(c.Param("cafe_id")); err != nil {
		h.log.Error("op", op,
			slog.String("error", err.Error()))
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "incorrect cafe ID format",
		})
	}

	resp, err := h.client.Categories(&cafeID)
	if err != nil {
		h.log.Error("op", op,
			slog.String("error", err.Error()))
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "internal server error",
		})
	}

	return c.JSON(http.StatusOK, resp)
}
