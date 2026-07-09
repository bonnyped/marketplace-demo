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
	existingProduct, err := s.repoProduct.List(ctx, &req.Name, nil)
	if err != nil {
		return entity.Product{}, err
	}
	if len(existingProduct) > 0 {
		return entity.Product{}, entity.ErrAlreadyExists
	}

	existingCategory, err := s.repoCategory.GetByGUIDs(ctx, []uuid.UUID{req.CategoryGUID})
	if err != nil {
		return entity.Product{}, err
	}
	if len(existingCategory) == 0 {
		return entity.Product{}, entity.ErrNotFound
	}

	now := time.Now()
	product := entity.Product{
		GUID:         uuid.Must(uuid.NewV4()),
		Name:         req.Name,
		Description:  req.Description,
		Price:        req.Price,
		CategoryGUID: req.CategoryGUID,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err = s.repoProduct.Create(ctx, product); err != nil {
		return entity.Product{}, err
	}

	return product, nil
}

func (s *srv) GetByGUIDs(ctx context.Context, guids []uuid.UUID) ([]entity.Product, error) {
	return s.repoProduct.GetByGUIDs(ctx, guids)
}

func (s *srv) Update(ctx context.Context, guid uuid.UUID, req entity.RequestProductUpdate) (entity.Product, error) {
	products, err := s.repoProduct.GetByGUIDs(ctx, []uuid.UUID{guid})
	if err != nil {
		return entity.Product{}, err
	}
	if len(products) == 0 {
		return entity.Product{}, entity.ErrNotFound
	}
	productToUpdate := products[0]

	if req.Name != "" {
		if err = s.scanNameDuplicate(ctx, guid, req.Name); err != nil {
			return entity.Product{}, err
		}
	}

	if !req.CategoryGUID.IsNil() {
		existing, err := s.repoCategory.GetByGUIDs(ctx, []uuid.UUID{req.CategoryGUID})
		if err != nil {
			return entity.Product{}, err
		}
		if len(existing) == 0 {
			return entity.Product{}, entity.ErrNotFound
		}

		productToUpdate.CategoryGUID = req.CategoryGUID
	}

	if req.Name != "" {
		productToUpdate.Name = req.Name
	}
	productToUpdate.Description = req.Description
	if req.Price != nil {
		productToUpdate.Price = *req.Price
	}
	productToUpdate.UpdatedAt = time.Now()

	if err = s.repoProduct.Update(ctx, productToUpdate); err != nil {
		return entity.Product{}, err
	}

	return productToUpdate, nil
}

func (s srv) scanNameDuplicate(ctx context.Context, guid uuid.UUID, newName string) error {
	products, err := s.repoProduct.List(ctx, &newName, nil)
	if err != nil {
		return err
	}

	for _, product := range products {
		if product.Name == newName && product.GUID != guid {
			return entity.ErrAlreadyExists
		}
	}

	return nil
}

func (s *srv) Delete(ctx context.Context, guid uuid.UUID) error {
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
}

func (s *srv) List(ctx context.Context, req entity.RequestProductList) ([]entity.Product, error) {
	return s.repoProduct.List(ctx, nil, req.CategoryGUID)
}
