package rcpostgres

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/bonnyped/order-service/internal/app/config/section"
	"github.com/rs/zerolog/log"
	"github.com/uptrace/opentelemetry-go-extra/otelgorm"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type Client struct {
	db  *gorm.DB
	cfg section.RepositoryPostgres
}

func (c *Client) DB() *gorm.DB {
	return c.db
}

func NewClient(ctx context.Context, cfg section.RepositoryPostgres) (*Client, error) {
	var err error

	log.Info().Msg("Initializing PostgreSQL connection")

	db, err := gorm.Open(postgres.Open(makeDSN(cfg)), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		return nil, fmt.Errorf("gorm.Open: %w", err)
	}

	if err = db.Use(otelgorm.NewPlugin(otelgorm.WithDBName(cfg.Name))); err != nil {
		return nil, fmt.Errorf("otelgorm plugin: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get sqlDB: %w", err)
	}

	sqlDB.SetMaxOpenConns(10)

	ctxT, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	if err = sqlDB.PingContext(ctxT); err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	return &(Client{
		db:  db,
		cfg: cfg,
	}), nil
}

func makeDSN(cfg section.RepositoryPostgres) string {
	var u url.URL
	u.Scheme = "postgres"
	u.Host = cfg.Address
	u.User = url.UserPassword(cfg.Username, cfg.Password)
	u.Path = cfg.Name

	args := make(url.Values)
	args.Set("sslmode", "disable")
	u.RawQuery = args.Encode()

	return u.String()
}

func (c *Client) Close() error {
	sqlDB, err := c.db.DB()
	if err != nil {
		return fmt.Errorf("get sqlDB: %w", err)
	}

	if err = sqlDB.Close(); err != nil {
		return fmt.Errorf("close sqlDB: %w", err)
	}

	return nil
}

func (c *Client) GetDB(ctx context.Context) *gorm.DB {
	v := getTxFromCtx(ctx)

	if v != nil {
		return v
	}

	return c.db
}

func (c *Client) InsideTx(ctx context.Context, fn func(ctx context.Context) error) error {
	if getTxFromCtx(ctx) != nil {
		return fn(ctx)
	}

	return c.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(ctxWithTx(ctx, tx))
	})
}
