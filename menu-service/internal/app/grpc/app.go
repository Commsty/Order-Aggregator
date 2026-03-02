package grpcapp

import (
	"fmt"
	"log/slog"
	grpcsrv "menu-service/internal/grpc"
	"menu-service/internal/service"
	"net"

	"google.golang.org/grpc"
)

type App struct {
	log        *slog.Logger
	gRPCServer *grpc.Server
	port       int
}

func New(
	service service.MenuService,
	port int,
	log *slog.Logger,
) *App {
	gRPCServer := grpc.NewServer()
	grpcsrv.Register(gRPCServer, service, log)

	return &App{
		gRPCServer: gRPCServer,
		port:       port,
		log:        log,
	}
}

func (a *App) MustRun() {
	if err := a.Run(); err != nil {
		panic(err)
	}
}

func (a *App) Run() error {
	const op = "grpcapp.Run"

	log := a.log.With(slog.String("op", op))
	log.Info("Starting gRPC server...")

	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", a.port))
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	log.Info("gRPC server is running", slog.String("addr", listener.Addr().String()))

	if err := a.gRPCServer.Serve(listener); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (a *App) Stop() {
	const op = "grpcapp.Stop"

	a.log.With(slog.String("op", op)).
		Info("Stopping gRPC server...")

	a.gRPCServer.GracefulStop()

	a.log.With(slog.String("op", op)).
		Info("gRPC server stopped")
}
