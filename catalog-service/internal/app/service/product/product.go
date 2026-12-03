package sproduct

import (
	"context"
	"time"

	"github.com/gofrs/uuid"

	"github.com/bonnyped/catalog-service/internal/app/entity"
	"github.com/bonnyped/catalog-service/internal/app/repository"
	"github.com/bonnyped/catalog-service/internal/app/service"
)

type srv struct {
	repoCategory repository.Category
	repoProduct  repository.Product
}

func NewService(repoProduct repository.Product, repoCategory repository.Category) service.Product {
	return &srv{
		repoCategory: repoCategory,
		repoProduct:  repoProduct,
	}
}

func (s *srv) Create(ctx context.Context, req entity.RequestProductCreate) (entity.Product, error) {
	var product entity.Product

	err := s.repoProduct.InsideTx(ctx, func(ctx context.Context) error {
		existingProduct, err := s.repoProduct.List(ctx, &req.Name, nil)
		if err != nil {
			return err
		}
		if len(existingProduct) > 0 {
			return entity.ErrAlreadyExists
		}

		existingCategory, err := s.repoCategory.GetByGUIDs(ctx, []uuid.UUID{req.CategoryGUID})
		if err != nil {
			return err
		}
		if len(existingCategory) == 0 {
			return entity.ErrNotFound
		}

		now := time.Now()
		product = entity.Product{
			GUID:         uuid.Must(uuid.NewV4()),
			Name:         req.Name,
			Description:  req.Description,
			Price:        req.Price,
			CategoryGUID: req.CategoryGUID,
			CreatedAt:    now,
			UpdatedAt:    now,
		}

		if err = s.repoProduct.Create(ctx, product); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return entity.Product{}, err
	}

	return product, nil
}

func (s *srv) GetByGUIDs(ctx context.Context, guids []uuid.UUID) ([]entity.Product, error) {
	return s.repoProduct.GetByGUIDs(ctx, guids)
}

func (s *srv) Update(ctx context.Context, guid uuid.UUID, req entity.RequestProductUpdate) (entity.Product, error) {
	var product entity.Product

	err := s.repoProduct.InsideTx(ctx, func(ctx context.Context) error {
		products, err := s.repoProduct.GetByGUIDs(ctx, []uuid.UUID{guid})
		if err != nil {
			return err
		}
		if len(products) == 0 {
			return entity.ErrNotFound
		}
		product = products[0]

		if req.Name != "" {
			products, err := s.repoProduct.List(ctx, &req.Name, nil)
			if err != nil {
				return err
			}

			for _, product := range products {
				if product.Name == req.Name && product.GUID != guid {
					return entity.ErrAlreadyExists
				}
			}
		}

		if !req.CategoryGUID.IsNil() {
			existing, err := s.repoCategory.GetByGUIDs(ctx, []uuid.UUID{req.CategoryGUID})
			if err != nil {
				return err
			}
			if len(existing) == 0 {
				return entity.ErrNotFound
			}

			product.CategoryGUID = req.CategoryGUID
		}

		if req.Name != "" {
			product.Name = req.Name
		}

		if req.Description != nil {
			product.Description = req.Description
		}

		if req.Price != nil {
			product.Price = *req.Price
		}
		product.UpdatedAt = time.Now()

		if err = s.repoProduct.Update(ctx, product); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return entity.Product{}, err
	}

	return product, nil
}

func (s *srv) Delete(ctx context.Context, guid uuid.UUID) error {
	err := s.repoProduct.InsideTx(ctx, func(ctx context.Context) error {
		products, err := s.repoProduct.GetByGUIDs(ctx, []uuid.UUID{guid})
		if err != nil {
			return err
		}

		if len(products) == 0 {
			return entity.ErrNotFound
		}

		if err = s.repoProduct.Delete(ctx, guid); err != nil {
			return err
		}

		return nil
	})

	return err
}

func (s *srv) List(ctx context.Context, req entity.RequestProductList) ([]entity.Product, error) {
	return s.repoProduct.List(ctx, nil, req.CategoryGUID)
}
