package rcredis

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/extra/redisotel/v9"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog/log"

	"github.com/bonnyped/worker-service/internal/app/config/section"
)

// Client встраивает *redis.Client — наружу доступны все команды go-redis напрямую.
type Client struct {
	*redis.Client
}

func NewClient(ctx context.Context, cfg section.RepositoryRedis) (*Client, error) {
	var err error
	log.Info().
		Str("address", cfg.Address).
		Int("db", cfg.DB).
		Msg("Подключение к Redis")

	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Address,
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	if err = redisotel.InstrumentTracing(rdb); err != nil {
		_ = rdb.Close()
		return nil, fmt.Errorf("redis: fail to start telemetry: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, time.Second*2)

	defer cancel()
	status := rdb.Ping(pingCtx)
	if status.Err() != nil {
		_ = rdb.Close()

		return nil, fmt.Errorf("redis: no ping: %w", status.Err())
	}

	log.Info().
		Str("address", cfg.Address).
		Int("DB", cfg.DB).
		Msg("Redis connected")

	return &Client{
		Client: rdb,
	}, nil
}
