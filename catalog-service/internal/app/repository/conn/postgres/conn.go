package rcpostgres

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"strconv"
	"time"

	"github.com/rs/zerolog/log"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"
	"github.com/uptrace/bun/extra/bunotel"
	"github.com/uptrace/bun/migrate"

	"github.com/bonnyped/catalog-service/internal/app/config/section"
	"github.com/bonnyped/catalog-service/migration"
)

type (
	Client struct {
		_bunDB
		rawBunDB *bun.DB

		cfg section.RepositoryPostgres
	}

	_bunDB = bun.IDB
)

func (c *Client) GetrawBunDB() *bun.DB {
	return c.rawBunDB
}

func (c *Client) Migrate(ctx context.Context) (oldVer, newVer int64, err error) {
	migrations := migrate.NewMigrations()

	if err := migrations.Discover(migration.Postgres); err != nil {
		return 0, 0, fmt.Errorf("failed to discover migrations: %w", err)
	}

	opts := []migrate.MigratorOption{
		migrate.WithTableName(c.cfg.MigrationTable),
		migrate.WithLocksTableName(c.cfg.MigrationTable + "_lock"),
		migrate.WithMarkAppliedOnSuccess(true),
	}

	m := migrate.NewMigrator(c.rawBunDB, migrations, opts...)

	if err := m.Init(ctx); err != nil {
		return 0, 0, fmt.Errorf("failed to init migrator: %w", err)
	}

	oldVer, err = getOldVer(ctx, m)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to get applied migrations: %w", err)
	}

	mg, err := m.Migrate(ctx)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to apply migrations: %w", err)
	}

	newVer, err = getNewVer(oldVer, mg)
	if err != nil {
		return oldVer, oldVer, fmt.Errorf("failed to get new version of migrations: %w", err)
	}

	return oldVer, newVer, nil
}

func getNewVer(oldVer int64, mg *migrate.MigrationGroup) (int64, error) {
	if mg.IsZero() {
		return oldVer, nil
	}

	newVer := oldVer

	for _, m := range mg.Migrations {
		n, err := getMigrationNum(m)
		if err != nil {
			return oldVer, err
		}

		if n > newVer {
			newVer = n
		}
	}

	return newVer, nil
}

func getOldVer(ctx context.Context, migrator *migrate.Migrator) (int64, error) {
	var oldVer int64

	ms, err := migrator.AppliedMigrations(ctx)
	if err != nil {
		return 0, err
	}

	if len(ms) == 0 {
		return 0, nil
	}

	oldVer, err = getMigrationNum(ms[0])
	if err != nil {
		return oldVer, err
	}

	return oldVer, nil
}

func getMigrationNum(m migrate.Migration) (int64, error) {
	n, err := strconv.ParseInt(m.Name, 10, 64)
	if err != nil {
		return 0, err
	}

	return n, nil
}

func NewClient(ctx context.Context, cfg section.RepositoryPostgres) (*Client, error) {
	log.Info().
		Str("read_timeout", cfg.ReadTimeout.String()).
		Str("write_timeout", cfg.WriteTimeout.String()).
		Msg("Initializing PostgreSQL connection")

	sqlDB := sql.OpenDB(pgdriver.NewConnector(
		pgdriver.WithDSN(makeDSN(cfg)),
		pgdriver.WithReadTimeout(cfg.ReadTimeout),
		pgdriver.WithWriteTimeout(cfg.WriteTimeout),
	))
	sqlDB.SetMaxOpenConns(10)
	sqlDB.SetMaxIdleConns(10)

	bunDB := bun.NewDB(sqlDB, pgdialect.New(), bun.WithDiscardUnknownColumns())
	bunDB.AddQueryHook(bunotel.NewQueryHook(
		bunotel.WithDBName(cfg.Name),
		bunotel.WithFormattedQueries(true),
	))

	ctxT, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	err := bunDB.PingContext(ctxT)
	if err != nil {
		_ = bunDB.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	return &Client{
		_bunDB:   newTxInjector(bunDB, sqlDB),
		rawBunDB: bunDB,
		cfg:      cfg,
	}, nil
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

func (c *Client) InsideTx(ctx context.Context, fn func(ctx context.Context) error) error {
	if getTxFromContext(ctx).Tx != nil {
		return fn(ctx)
	}

	tx, err := c.rawBunDB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}

	done := false
	defer func() {
		if !done {
			_ = tx.Rollback()
		}
	}()

	ctx = setTxToContext(ctx, tx)
	err = fn(ctx)
	if err != nil {
		return err
	}
	done = true

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}
