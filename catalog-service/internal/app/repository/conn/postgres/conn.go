package rcpostgres

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/url"
	"time"

	"github.com/uptrace/bun"

	"github.com/bonnyped/catalog-service/internal/app/config/section"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"
)

type (
	Client struct {
		_bunDB
		rawBunDB *bun.DB

		cfg section.RepositoryPostgres
	}

	_bunDB = bun.IDB
)

func (c *Client) GetRawBunDB() *bun.DB {
	return c.rawBunDB
}

func NewClient(ctx context.Context, cfg section.RepositoryPostgres) (*Client, error) {
	logger := log.Default()
	logger.Printf("postgres timeouts: read=%v write=%v", cfg.ReadTimeout, cfg.WriteTimeout)

	db := sql.OpenDB(pgdriver.NewConnector(
		pgdriver.WithDSN(makeDSN(cfg)),
		pgdriver.WithReadTimeout(cfg.ReadTimeout),
		pgdriver.WithWriteTimeout(cfg.WriteTimeout),
	))
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(10)

	bunDB := bun.NewDB(db, pgdialect.New(), bun.WithDiscardUnknownColumns())

	ctxT, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	err := bunDB.PingContext(ctxT)
	if err != nil {
		_ = bunDB.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	return &(Client{
		_bunDB:   bunDB,
		rawBunDB: bunDB,
		cfg:      cfg}), nil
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
