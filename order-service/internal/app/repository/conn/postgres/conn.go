package rcpostgres

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"time"

	"github.com/bonnyped/order-service/internal/app/config/section"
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
	log.Println("Initializing PostgreSQL connection")

	db, err := gorm.Open(postgres.Open(makeDSN(cfg)), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		return nil, fmt.Errorf("gorm.Open: %w", err)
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

// TODO: Реализуйте GetDB(ctx context.Context) *gorm.DB.
// Если в контексте есть активная транзакция — возвращает её.
// Иначе — возвращает c.db (сырое подключение).
func (c *Client) GetDB(ctx context.Context) *gorm.DB {
	v := getTxFromCtx(ctx)

	if v != nil {
		return v
	}

	return c.db
}

// TODO: Реализуйте InsideTx(ctx context.Context, fn func(ctx context.Context) error) error.
//  1. Если в контексте уже есть транзакция (reentrancy) — вызвать fn(ctx) напрямую.
//  2. Иначе — обернуть fn в c.db.WithContext(ctx).Transaction().
//     GORM автоматически выполнит BEGIN/COMMIT/ROLLBACK.
//     Передайте в fn новый контекст с транзакцией через ctxWithTx.
func (c *Client) InsideTx(ctx context.Context, fn func(ctx context.Context) error) error {
	if getTxFromCtx(ctx) != nil {
		return fn(ctx)
	}

	err := c.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(ctxWithTx(ctx, tx))
	})
	if err != nil {
		return err
	}

	return nil
}
