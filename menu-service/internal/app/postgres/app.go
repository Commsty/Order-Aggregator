package pgrsapp

import (
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
)

type App struct {
	log  *slog.Logger
	pool *pgxpool.Pool
}

func New(
	pool *pgxpool.Pool,
	log *slog.Logger,
) *App {
	return &App{
		pool: pool,
		log:  log,
	}
}

func (a *App) Stop() {
	const op = "pgrsapp.Stop"

	a.log.With(slog.String("op", op)).
		Info("Closing postgres connection pool...")

	a.pool.Close()

	a.log.With(slog.String("op", op)).
		Info("Postgres connection pool closed")
}
