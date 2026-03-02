package app

import (
	"api-gateway/config"
	httpapp "api-gateway/internal/app/http"
	"api-gateway/internal/app/router"
	"api-gateway/internal/application/presenters"
	ordercmd "api-gateway/internal/application/usecases/order"
	httpcafe "api-gateway/internal/delivery/http/cafe"
	httpmenu "api-gateway/internal/delivery/http/menu"
	httporder "api-gateway/internal/delivery/http/order"
	httpparsers "api-gateway/internal/delivery/parsers"
	menusrv "api-gateway/internal/infrastructure/clients/menu-service"
	ordersrv "api-gateway/internal/infrastructure/clients/order-service"
	grpcmappers "api-gateway/internal/infrastructure/mappers/order-service"
	grpcparsers "api-gateway/internal/infrastructure/parsers/errors/order-service"
	"log/slog"
	"net"
	"strconv"

	"github.com/go-playground/validator/v10"
)

type App struct {
	HttpServer *httpapp.App
}

func New(
	cfg *config.AppConfiguration,
	log *slog.Logger,
) *App {
	// external service clients
	menuClient := initMenuClient(cfg, log)
	orderClient := initOrderClient(cfg, log)

	// application layer
	validator := validator.New()
	presenter := presenters.NewValidationPresenter()
	createOrderUseCase := ordercmd.NewCreateOrderCmd(validator, presenter, orderClient)

	// delivery layer
	httpOrderParser := httpparsers.NewOrderParser(log)
	handlers := initHandlers(menuClient, httpOrderParser, createOrderUseCase, log)

	// routing and HTTP server
	router := router.SetUpRouter(
		handlers.cafe,
		handlers.item,
		handlers.category,
		handlers.topping,
		handlers.order,
		log,
	)

	httpApp := httpapp.New(cfg, log)
	httpApp.RouteClients(router)

	return &App{
		HttpServer: httpApp,
	}
}

func initMenuClient(cfg *config.AppConfiguration, log *slog.Logger) *menusrv.MenuClient {
	address := net.JoinHostPort(cfg.Clients.MenuClient.Host, strconv.Itoa(cfg.Clients.MenuClient.Port))
	return menusrv.NewMenuClient(address, log)
}

func initOrderClient(cfg *config.AppConfiguration, log *slog.Logger) *ordersrv.OrderClient {
	address := net.JoinHostPort(cfg.Clients.OrderClient.Host, strconv.Itoa(cfg.Clients.OrderClient.Port))
	mapper := grpcmappers.NewMapper()
	errorParser := grpcparsers.NewOrderErrorParser()
	return ordersrv.NewOrderClient(address, mapper, errorParser, log)
}

type httpHandlers struct {
	cafe     *httpcafe.CafeHandler
	item     *httpmenu.MenuItemHandler
	category *httpmenu.CategoryHandler
	topping  *httpmenu.ToppingHandler
	order    *httporder.OrderHandler
}

func initHandlers(
	menuClient *menusrv.MenuClient,
	orderParser *httpparsers.OrderParser,
	createOrderUseCase *ordercmd.CreateOrderCmd,
	log *slog.Logger,
) *httpHandlers {
	return &httpHandlers{
		cafe:     httpcafe.NewCafeHandler(menuClient, log),
		item:     httpmenu.NewMenuItemHandler(menuClient, log),
		category: httpmenu.NewCategoryHandler(menuClient, log),
		topping:  httpmenu.NewToppingHandler(menuClient, log),
		order:    httporder.NewOrderHandler(orderParser, createOrderUseCase, log),
	}
}
