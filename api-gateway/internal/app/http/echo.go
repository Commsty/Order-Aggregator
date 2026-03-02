package httpapp

import (
	"api-gateway/config"
	authmw "api-gateway/internal/app/middleware/auth"
	idempmw "api-gateway/internal/app/middleware/idempotency"
	logging "api-gateway/internal/app/middleware/logging"
	metamw "api-gateway/internal/app/middleware/meta"
	timeouts "api-gateway/internal/app/middleware/timeouts"
	"api-gateway/internal/app/router"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/labstack/echo/v4"
)

type App struct {
	e    *echo.Echo
	port int
	log  *slog.Logger
}

func New(
	cfg *config.AppConfiguration,
	log *slog.Logger,
) *App {
	e := echo.New()
	e.Use(metamw.NewMetaSetter())
	e.Use(logging.NewLogger(log))
	e.Use(timeouts.Timeout(cfg))
	e.Use(authmw.ExtractUserID(log))
	e.Use(idempmw.ExtractIdempotencyKey())
	return &App{
		e:    e,
		port: cfg.App.Port,
		log:  log,
	}
}

func (a *App) MustRun() {
	if err := a.Run(); err != nil {
		panic(err)
	}
}

func (a *App) Run() error {
	const op = "httpapp.Run"

	log := a.log.With(slog.String("op", op))
	log.Info("Starting HTTP server...")

	if err := a.e.Start(":" + strconv.Itoa(a.port)); err != nil {
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		log.Error("Failed to run HTTP server")
		return err
	}

	return nil
}

func (a *App) Stop() {
	const op = "httpapp.Stop"
	const shutDownTimeout time.Duration = 10 * time.Second

	log := a.log.With(slog.String("op", op))
	log.Info("Stopping HTTP server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutDownTimeout)
	defer cancel()

	err := a.e.Shutdown(shutdownCtx)
	if err != nil {
		log.Warn("HTTP server stopped with force")

		err := a.e.Close()
		if err != nil {
			log.Error("HTTP server shut down with process termination")
		}
	}

	log.Info("HTTP server stopped")
}

func (a *App) RouteClients(router *router.RouteController) {

	for _, route := range router.Routes {
		switch route.Method {
		case http.MethodGet:
			a.e.GET(route.Path, route.F)
		case http.MethodPost:
			a.e.POST(route.Path, route.F)
		case http.MethodPut:
			a.e.PUT(route.Path, route.F)
		case http.MethodPatch:
			a.e.PATCH(route.Path, route.F)
		case http.MethodOptions:
			a.e.OPTIONS(route.Path, route.F)
		case http.MethodHead:
			a.e.HEAD(route.Path, route.F)
		case http.MethodDelete:
			a.e.DELETE(route.Path, route.F)
		default:
			panic(fmt.Errorf("unknown method"))
		}
	}
}
