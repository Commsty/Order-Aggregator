package pgrsapp

import (
	"context"
	"fmt"
	"log/slog"
	"order-service/config"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	connectionTimeout = 5 * time.Second
	maxConns          = 15
	minConns          = 1
	healthCheckPeriod = 5 * time.Second
	maxConnLifetime   = 30 * time.Minute
)

type App struct {
	log  *slog.Logger
	cfg  *config.PostgresConfiguration
	pool *pgxpool.Pool
}

func New(
	cfg *config.PostgresConfiguration,
	log *slog.Logger,
) *App {

	var pool *pgxpool.Pool
	var err error

	if pool, err = connect(cfg); err != nil {
		panic(err)
	}

	return &App{
		log:  log,
		cfg:  cfg,
		pool: pool,
	}
}

func (a *App) MustRun() {
	ctx, cancel := context.WithTimeout(context.Background(), connectionTimeout)
	defer cancel()

	if err := a.pool.Ping(ctx); err != nil {
		panic(err)
	}

	a.log.Info("Postgres connection established")
}

func (a *App) Stop() {
	const op = "pgrsapp.Stop"

	if a.pool == nil {
		return
	}

	a.log.With(slog.String("op", op)).
		Info("Closing postgres connection pool...")

	a.pool.Close()

	a.log.With(slog.String("op", op)).
		Info("Postgres connection pool closed")
}

func (a *App) GetPool() *pgxpool.Pool {
	return a.pool
}

func connect(cfg *config.PostgresConfiguration) (*pgxpool.Pool, error) {
	const op = "pgrsapp.connect"

	ctx, cancel := context.WithTimeout(context.Background(), connectionTimeout)
	defer cancel()

	connectionString := fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.Name,
		cfg.SSLMode,
	)

	config, err := pgxpool.ParseConfig(connectionString)
	if err != nil {
		return nil, err
	}

	config.MaxConns = maxConns
	config.MinConns = minConns
	config.HealthCheckPeriod = healthCheckPeriod
	config.MaxConnLifetime = maxConnLifetime

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, err
	}

	return pool, nil
}
