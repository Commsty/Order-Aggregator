package app

import (
	"log/slog"
	"net"
	"order-service/config"
	dbapp "order-service/internal/app/connections/postgres"
	kvapp "order-service/internal/app/connections/redis"
	grpcapp "order-service/internal/app/grpc"
	"order-service/internal/app/logging"
	"order-service/internal/application/interfaces"
	"order-service/internal/application/presenters"
	idempsrv "order-service/internal/application/services/idempotency"
	menusrv "order-service/internal/application/services/menu"
	ordersrv "order-service/internal/application/services/order"
	ordercmd "order-service/internal/application/usecases"
	menucl "order-service/internal/infrastructure/clients/menu-service"
	postgres "order-service/internal/infrastructure/database"
	redis "order-service/internal/infrastructure/kv"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/go-playground/validator/v10"
)

type App struct {
	log        *slog.Logger
	GRPCServer *grpcapp.App
	DB         *dbapp.App
	KV         *kvapp.App
}

func New(
	cfg *config.AppConfiguration,
) *App {
	// logger
	log := logging.SetupLogger(cfg.App.Env)

	// external util clients
	dbApp := dbapp.New(cfg.Postgres, log)
	db := initDatabaseClient(dbApp)

	kvApp := kvapp.New(cfg.Redis, log)
	kv := initKVClient(log, kvApp)

	// external service clients
	menuClient := initMenuClient(cfg, log)

	// application layer
	validator := validator.New()
	presenter := presenters.NewValidationPresenter()
	menuService := menusrv.NewMenuService(log, menuClient)
	orderService := ordersrv.NewOrderService(log, db)
	orderIdempSrv := idempsrv.NewIdempotencyService(log, kv, db)

	// usecases
	createOrderUseCase := ordercmd.NewCreateOrderCmd(log, validator, presenter, menuService, orderService, orderIdempSrv)

	// delivery
	grpcApp := grpcapp.New(log, cfg.App.Port, createOrderUseCase)

	return &App{
		log:        log,
		GRPCServer: grpcApp,
		DB:         dbApp,
		KV:         kvApp,
	}
}

func (a *App) WaitForShutdown() {
	stopChannel := make(chan os.Signal, 1)
	signal.Notify(stopChannel, syscall.SIGTERM, syscall.SIGINT)

	signal := <-stopChannel

	a.log.Info("Stopping order service...",
		slog.String("signal", signal.String()))

	a.GRPCServer.Stop()
	a.DB.Stop()
	a.KV.Stop()
	a.log.Info("Order service stopped")
}

func initMenuClient(cfg *config.AppConfiguration, log *slog.Logger) interfaces.MenuClient {
	address := net.JoinHostPort(cfg.Clients.MenuClient.Host, strconv.Itoa(cfg.Clients.MenuClient.Port))
	return menucl.NewMenuClient(address, log)
}

func initDatabaseClient(dbApp *dbapp.App) *postgres.PostgresOrderRepository {
	return postgres.NewPostgresOrderRepository(dbApp.GetPool())
}

func initKVClient(log *slog.Logger, kvApp *kvapp.App) *redis.KVRepository {
	return redis.NewKVRepository(kvApp.GetClient(), log)
}
