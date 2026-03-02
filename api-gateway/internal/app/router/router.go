package router

import (
	httpcafe "api-gateway/internal/delivery/http/cafe"
	httpmenu "api-gateway/internal/delivery/http/menu"
	httporder "api-gateway/internal/delivery/http/order"
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v4"
)

type Route struct {
	Method string
	Path   string
	F      echo.HandlerFunc
}

type RouteController struct {
	Routes []Route
	log    *slog.Logger
}

func SetUpRouter(
	cafeH *httpcafe.CafeHandler,
	itemH *httpmenu.MenuItemHandler,
	categoryH *httpmenu.CategoryHandler,
	toppingH *httpmenu.ToppingHandler,
	orderH *httporder.OrderHandler,
	log *slog.Logger,
) *RouteController {
	routes := []Route{
		{
			Method: http.MethodGet,
			Path:   "/cafes/:cafe_id/menu",
			F:      itemH.Menu,
		},
		{
			Method: http.MethodGet,
			Path:   "/cafes/:cafe_id/menu/categories",
			F:      categoryH.Categories,
		},
		{
			Method: http.MethodGet,
			Path:   "/cafes/:cafe_id/categories/toppings",
			F:      toppingH.Toppings,
		},
		{
			Method: http.MethodPost,
			Path:   "/cafes",
			F:      cafeH.CreateCafe,
		},
		{
			Method: http.MethodPost,
			Path:   "/cafes/:cafe_id/menu",
			F:      itemH.CreateMenuItem,
		},
		{
			Method: http.MethodPost,
			Path:   "/cafes/:cafe_id/category/:category_id/toppings",
			F:      toppingH.CreateTopping,
		},
		{
			Method: http.MethodPost,
			Path:   "/cafes/:cafe_id/order",
			F:      orderH.CreateOrder,
		},
	}
	return &RouteController{
		Routes: routes,
		log:    log,
	}
}
