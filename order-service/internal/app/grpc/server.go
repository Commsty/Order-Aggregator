package grpcapp

import (
	"fmt"
	"log/slog"
	"net"
	logmw "order-service/internal/app/interceptors"
	"order-service/internal/application/usecases"
	grpcsrv "order-service/internal/delivery/grpc"

	"google.golang.org/grpc"
)

type App struct {
	log        *slog.Logger
	port       int
	gRPCServer *grpc.Server
}

func New(
	log *slog.Logger,
	port int,
	command *usecases.CreateOrder,
) *App {
	gRPCServer := grpc.NewServer(
		grpc.UnaryInterceptor(logmw.UnaryServerInterceptor(log)),
	)

	grpcsrv.Register(gRPCServer, command, log)

	return &App{
		log:        log,
		port:       port,
		gRPCServer: gRPCServer,
	}
}

func (a *App) MustRun() {
	a.log.Info("Starting order service...")
	if err := a.Start(); err != nil {
		panic(err)
	}
}

func (a *App) Start() error {
	const op = "grpcapp.Start"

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

func (a *App) MustStart() {
	if err := a.Start(); err != nil {
		panic(err)
	}
}

func (a *App) Stop() {
	const op = "grpcapp.Stop"

	a.log.With(slog.String("op", op)).
		Info("Stopping gRPC server...")

	a.gRPCServer.GracefulStop()

	a.log.With(slog.String("op", op)).
		Info("gRPC server stopped")
}
