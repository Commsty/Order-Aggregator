package app

import (
	"context"
	"log/slog"
	"menu-service/config"
	grpcapp "menu-service/internal/app/grpc"
	pgrsapp "menu-service/internal/app/postgres"
	pconn "menu-service/internal/connect/postgres"
	sconn "menu-service/internal/connect/s3"
	"menu-service/internal/repository/postgres"
	"menu-service/internal/repository/s3"
	"menu-service/internal/service"
	"time"
)

const creationTime = 5 * time.Second

type App struct {
	GRPCServer   *grpcapp.App
	DBConnection *pgrsapp.App
	service      service.MenuService
}

func New(
	cfg *config.AppConfiguration,
	log *slog.Logger,
) *App {
	ctx, cancel := context.WithTimeout(context.Background(), creationTime)
	defer cancel()

	db, err := pconn.Init(ctx, cfg)
	if err != nil {
		panic(err)
	}

	binDB, err := sconn.Init(ctx, cfg)
	if err != nil {
		panic(err)
	}

	menuRepo := postgres.NewMenuRepository(db, log)
	binRepo := s3.NewBinaryRepository(binDB, log)

	service := service.NewMenuService(menuRepo, binRepo, log)

	gRPCServer := grpcapp.New(service, cfg.App.Port, log)
	pgApp := pgrsapp.New(db, log)
	return &App{
		GRPCServer:   gRPCServer,
		DBConnection: pgApp,
		service:      service,
	}
}
