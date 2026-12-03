package pcategory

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

func NewRepoFromPostgres(client *rcpostgres.Client) repository.Category {
	return &repoPg{_DB: client}
}

func (r *repoPg) Create(ctx context.Context, category entity.Category) error {
	_, err := r._DB.
		NewInsert().
		Model(&category).
		Exec(ctx)

	return err
}

func (r *repoPg) GetByGUIDs(ctx context.Context, guids []uuid.UUID) ([]entity.Category, error) {
	var (
		categories []entity.Category
		err        error
	)
	err = r._DB.NewSelect().
		Model(&categories).
		Column("*").
		Where("guid IN (?)", bun.List(guids)).
		Scan(ctx)

	return categories, err
}

func (r *repoPg) Update(ctx context.Context, category entity.Category) error {
	res, err := r._DB.NewUpdate().
		Model(&category).
		ExcludeColumn("id", "created_at").
		WherePK().
		Exec(ctx)

	return rcpostgres.UpdateErr(res, err)
}

func (r *repoPg) Delete(ctx context.Context, guid uuid.UUID) error {
	_, err := r._DB.NewDelete().
		Model((*entity.Category)(nil)).
		Where("guid = ?", guid).
		Exec(ctx)

	return rcpostgres.DeleteErr(err)
}

func (r *repoPg) List(ctx context.Context, name *string) ([]entity.Category, error) {
	var (
		categories []entity.Category
		err        error
	)

	query := r._DB.
		NewSelect().
		Model(&categories)

	if name != nil {
		query.Where("name = ?", *name)
	}

	err = query.Scan(ctx)

	return categories, err
}
