package sorder

import (
	"context"
	"fmt"
	"time"

	"github.com/bonnyped/order-service/internal/app/entity"
	"github.com/bonnyped/order-service/internal/app/repository"
	"github.com/bonnyped/order-service/internal/app/service"
	"github.com/gofrs/uuid"
)

type srv struct {
	repoOrder repository.Order
}

func NewService(repoOrder repository.Order) service.Order {
	return &srv{repoOrder: repoOrder}
}

func (s *srv) Create(ctx context.Context, req entity.RequestOrderCreate) (entity.Order, error) {
	var (
		totalPrice int64
		err        error
	)
	orderItems := make([]entity.OrderItem, len(req.Items))
	orderGUID := uuid.Must(uuid.NewV4())

	now := time.Now()

	for idx, item := range req.Items {
		totalPrice += item.UnitPrice * int64(item.Quantity)
		orderItems[idx] = entity.OrderItem{
			GUID:        uuid.Must(uuid.NewV4()),
			OrderGUID:   orderGUID,
			ProductGUID: item.ProductGUID,
			Quantity:    item.Quantity,
			UnitPrice:   item.UnitPrice,
			CreatedAt:   now,
			UpdatedAt:   now,
		}
	}

	order := entity.Order{
		GUID:       orderGUID,
		UserGUID:   req.UserGUID,
		TotalPrice: totalPrice,
		Currency:   req.Currency,
		Status:     "pending",
		CreatedAt:  now,
		UpdatedAt:  now,
		Items:      orderItems,
	}

	if err = s.repoOrder.Create(ctx, order); err != nil {
		return entity.Order{}, fmt.Errorf("fail to create order: %w", err)
	}

	return order, nil
}

func (s *srv) GetByGUID(ctx context.Context, guid uuid.UUID) (entity.Order, error) {
	order, err := s.repoOrder.GetByGUID(ctx, guid)
	if err != nil {
		return entity.Order{}, fmt.Errorf("GetByGUID: %w", err)
	}

	return order, nil
}

func (s *srv) Update(ctx context.Context, guid uuid.UUID, req entity.RequestOrderUpdate) (entity.Order, error) {
	var (
		order entity.Order
		err   error
	)

	err = s.repoOrder.InsideTx(ctx, func(ctx context.Context) error {
		if order, err = s.repoOrder.GetByGUID(ctx, guid); err != nil {
			return fmt.Errorf("GetByGUID: %w", err)
		}

		order.Status = req.Status
		order.UpdatedAt = time.Now()

		if err = s.repoOrder.Update(ctx, order); err != nil {
			return fmt.Errorf("Update: %w", err)
		}

		return nil
	})
	if err != nil {
		return entity.Order{}, fmt.Errorf("update fail: %w", err)
	}

	return order, nil
}

func (s *srv) Delete(ctx context.Context, guid uuid.UUID) error {
	var err error

	err = s.repoOrder.InsideTx(ctx, func(ctx context.Context) error {
		if _, err = s.repoOrder.GetByGUID(ctx, guid); err != nil {
			return fmt.Errorf("GetByGUID: %w", err)
		}

		if err = s.repoOrder.Delete(ctx, guid); err != nil {
			return fmt.Errorf("Delete: %w", err)
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("delete failed: %w", err)
	}

	return nil
}

func (s *srv) List(ctx context.Context, req entity.RequestOrderList) ([]entity.Order, error) {
	return s.repoOrder.List(ctx, req.Status, req.UserGUID)
}
