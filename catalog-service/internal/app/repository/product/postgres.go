package pproduct

import (
	"context"

	"github.com/gofrs/uuid"
	"github.com/uptrace/bun"

	"github.com/bonnyped/catalog-service/internal/app/entity"
	"github.com/bonnyped/catalog-service/internal/app/repository"
	rcpostgres "github.com/bonnyped/catalog-service/internal/app/repository/conn/postgres"
)

type (
	repoPg struct {
		*_DB
	}

	_DB = rcpostgres.Client
)

func NewRepoFromPostgres(client *rcpostgres.Client) repository.Product {
	return &repoPg{_DB: client}
}

func (r *repoPg) Create(ctx context.Context, product entity.Product) error {
	_, err := r._DB.
		NewInsert().
		Model(&product).
		Exec(ctx)

	return err
}

func (r *repoPg) GetByGUIDs(ctx context.Context, guids []uuid.UUID) ([]entity.Product, error) {
	var (
		products []entity.Product
		err      error
	)
	err = r._DB.NewSelect().
		Model(&products).
		Column("*").
		Where("guid IN (?)", bun.List(guids)).
		Scan(ctx)

	return products, err
}

func (r *repoPg) Update(ctx context.Context, product entity.Product) error {
	res, err := r._DB.NewUpdate().
		Model(&product).
		ExcludeColumn("id", "created_at").
		WherePK().
		Exec(ctx)

	return rcpostgres.UpdateErr(res, err)
}

func (r *repoPg) Delete(ctx context.Context, guid uuid.UUID) error {
	_, err := r._DB.NewDelete().
		Model((*entity.Product)(nil)).
		Where("guid = ?", guid).
		Exec(ctx)

	return rcpostgres.DeleteErr(err)
}

func (r *repoPg) List(ctx context.Context, name *string, categoryGUID *uuid.UUID) ([]entity.Product, error) {
	var (
		products []entity.Product
		err      error
	)

	query := r._DB.
		NewSelect().
		Model(&products)

	if name != nil {
		query.Where("name = ?", *name)
	}

	if categoryGUID != nil {
		query.Where("category_guid = ?", *categoryGUID)
	}

	err = query.Scan(ctx)

	return products, err
}
