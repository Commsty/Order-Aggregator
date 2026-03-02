package redapp

import (
	"context"
	"log/slog"
	"net"
	"order-service/config"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	connectionTimeout = 5 * time.Second
	poolSize          = 10
	minIdleConns      = 3
	poolTimeout       = 4 * time.Second
	idleTimeout       = 5 * time.Minute
	maxRetries        = 3
)

type App struct {
	log    *slog.Logger
	cfg    *config.RedisConfiguration
	client *redis.Client
}

func New(
	cfg *config.RedisConfiguration,
	log *slog.Logger,
) *App {

	var client *redis.Client
	var err error

	if client, err = connect(cfg); err != nil {
		panic(err)
	}

	return &App{
		log:    log,
		cfg:    cfg,
		client: client,
	}
}

func (a *App) MustRun() {
	ctx, cancel := context.WithTimeout(context.Background(), connectionTimeout)
	defer cancel()

	if err := a.client.Ping(ctx).Err(); err != nil {
		panic(err)
	}

	a.log.Info("Redis connection established")
}

func (a *App) Stop() {
	const op = "redapp.Stop"

	if a.client == nil {
		return
	}

	a.log.With(slog.String("op", op)).
		Info("Closing redis connection...")

	if err := a.client.Close(); err != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		a.client.ClientKill(ctx, strconv.Itoa(a.cfg.Port))

		a.log.With(slog.String("op", op)).
			Warn("Redis connection killed by force", slog.String("error", err.Error()))
	} else {
		a.log.With(slog.String("op", op)).
			Info("Redis connection closed")
	}
}

func (a *App) GetClient() *redis.Client {
	return a.client
}

func connect(cfg *config.RedisConfiguration) (*redis.Client, error) {
	const op = "redapp.connect"

	client := redis.NewClient(&redis.Options{
		Addr:            net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)),
		Password:        cfg.Password,
		DB:              cfg.DB,
		PoolSize:        poolSize,
		MinIdleConns:    minIdleConns,
		PoolTimeout:     poolTimeout,
		ConnMaxIdleTime: idleTimeout,
		MaxRetries:      maxRetries,
	})

	return client, nil
}
