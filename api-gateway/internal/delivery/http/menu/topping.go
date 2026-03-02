package httpmenu

import (
	menudto "api-gateway/internal/application/dto/menu"
	menusrv "api-gateway/internal/infrastructure/clients/menu-service"
	"log/slog"
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type ToppingHandler struct {
	client *menusrv.MenuClient
	log    *slog.Logger
}

func NewToppingHandler(
	client *menusrv.MenuClient,
	log *slog.Logger,
) *ToppingHandler {
	return &ToppingHandler{
		client: client,
		log:    log,
	}
}

func (h ToppingHandler) Toppings(c echo.Context) error {
	const op = "httpctrl.Toppings"

	var cafeID uuid.UUID
	var err error
	if cafeID, err = uuid.Parse(c.Param("cafe_id")); err != nil {
		h.log.Error("op", op,
			slog.String("error", err.Error()))
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "incorrect cafe ID format",
		})
	}

	resp, err := h.client.Toppings(&cafeID)
	if err != nil {
		h.log.Error("op", op,
			slog.String("error", err.Error()))
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "internal server error",
		})
	}

	return c.JSON(http.StatusOK, resp)
}

func (h ToppingHandler) CreateTopping(c echo.Context) error {
	const op = "httpctrl.CreateTopping"

	var cafeID, categoryID uuid.UUID
	var err error
	if cafeID, err = uuid.Parse(c.Param("cafe_id")); err != nil {
		h.log.Error("op", op,
			slog.String("error", err.Error()))
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "incorrect cafe ID format",
		})
	}
	if categoryID, err = uuid.Parse(c.Param("category_id")); err != nil {
		h.log.Error("op", op,
			slog.String("error", err.Error()))
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "incorrect category ID format",
		})
	}

	req := menudto.ToppingCreationRequest{
		CafeID:     cafeID.String(),
		CategoryID: categoryID.String(),
	}

	if err := c.Bind(&req); err != nil {
		h.log.Error("op", op,
			slog.String("error", err.Error()))
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "incorrect request structure",
		})
	}

	resp, err := h.client.CreateTopping(&req)
	if err != nil {
		h.log.Error("op", op,
			slog.String("error", err.Error()))
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "internal server error",
		})
	}

	return c.JSON(http.StatusCreated, resp)
}
