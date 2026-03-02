package pconn

import (
	"context"
	"fmt"
	"log"
	"menu-service/config"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	MaxConnectionAttempts = 5
)

func Init(ctx context.Context, cfg *config.AppConfiguration) (*pgxpool.Pool, error) {

	connectionString := fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.Postgres.User,
		cfg.Postgres.Password,
		cfg.Postgres.Host,
		cfg.Postgres.Port,
		cfg.Postgres.Name,
		cfg.Postgres.SSLMode,
	)

	config, err := pgxpool.ParseConfig(connectionString)
	if err != nil {
		return nil, err
	}

	config.MaxConns = 15
	config.MinConns = 1
	config.HealthCheckPeriod = 5 * time.Second
	config.MaxConnLifetime = 30 * time.Minute

	var pool *pgxpool.Pool
	for i := range MaxConnectionAttempts {

		pool, err = pgxpool.NewWithConfig(ctx, config)
		if err == nil {
			break
		}

		log.Printf("Attempt to connect DB №%d: %v", i+1, err)
		time.Sleep(1 * time.Second)
	}

	if err != nil {
		return nil, err
	}

	err = ensureSchema(ctx, pool)
	if err != nil {
		return nil, err
	}

	return pool, nil
}
