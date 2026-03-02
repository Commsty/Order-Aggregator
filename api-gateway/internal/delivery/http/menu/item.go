package httpmenu

import (
	menudto "api-gateway/internal/application/dto/menu"
	menusrv "api-gateway/internal/infrastructure/clients/menu-service"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type MenuItemHandler struct {
	client *menusrv.MenuClient
	log    *slog.Logger
}

func NewMenuItemHandler(
	client *menusrv.MenuClient,
	log *slog.Logger,
) *MenuItemHandler {
	return &MenuItemHandler{
		client: client,
		log:    log,
	}
}

func (h MenuItemHandler) Menu(c echo.Context) error {
	const op = "httpctrl.Menu"

	var cafeID uuid.UUID
	var err error
	if cafeID, err = uuid.Parse(c.Param("cafe_id")); err != nil {
		h.log.Error("op", op,
			slog.String("error", err.Error()))
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "incorrect cafe ID format",
		})
	}

	resp, err := h.client.Menu(&cafeID)
	if err != nil {
		h.log.Error("op", op,
			slog.String("error", err.Error()))
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "internal server error",
		})
	}

	return c.JSON(http.StatusOK, resp)
}

func (h MenuItemHandler) CreateMenuItem(c echo.Context) error {
	const op = "httpctrl.CreateMenuItem"

	var cafeID uuid.UUID
	var err error
	if cafeID, err = uuid.Parse(c.Param("cafe_id")); err != nil {
		h.log.Error("op", op,
			slog.String("error", err.Error()))
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "incorrect cafe ID format",
		})
	}

	form, err := c.MultipartForm()
	if err != nil {
		h.log.Error("op", op,
			slog.String("error", err.Error()))
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "invalid multipart form",
		})
	}

	jsonData := form.Value["data"]
	if len(jsonData) == 0 {
		h.log.Error("op", op,
			slog.String("error", "missing data field"))
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "missing data field",
		})
	}

	req := menudto.MenuItemCreationRequest{
		CafeID: cafeID.String(),
	}

	if err := json.Unmarshal([]byte(jsonData[0]), &req); err != nil {
		h.log.Error("op", op,
			slog.String("error", err.Error()))
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "incorrect data field structure",
		})
	}

	partitialCreate := false
	filePhoto, err := c.FormFile("photo")
	if err != nil {
		partitialCreate = true
		h.log.Warn("op", op,
			slog.String("warning", "no photo uploaded"))
	} else {
		src, err := filePhoto.Open()
		if err != nil {
			h.log.Error("op", op,
				slog.String("error", err.Error()))
			return c.JSON(http.StatusInternalServerError, map[string]string{
				"error": "failed to open uploaded photo",
			})
		}
		defer src.Close()

		req.Photo, err = io.ReadAll(src)
		if err != nil {
			h.log.Error("op", op,
				slog.String("error", err.Error()))
			return c.JSON(http.StatusInternalServerError, map[string]string{
				"error": "failed to process uploaded photo",
			})
		}
	}

	resp, err := h.client.CreateMenuItem(&req)
	if err != nil {
		h.log.Error("op", op,
			slog.String("error", err.Error()))
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "internal server error",
		})
	}

	if partitialCreate {
		return c.JSON(http.StatusPartialContent, resp)
	}
	return c.JSON(http.StatusCreated, resp)
}
