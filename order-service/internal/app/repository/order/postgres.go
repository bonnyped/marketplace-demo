package porder

import (
	"context"
	"errors"
	"fmt"

	"github.com/bonnyped/order-service/internal/app/entity"
	"github.com/bonnyped/order-service/internal/app/repository"
	rcpostgres "github.com/bonnyped/order-service/internal/app/repository/conn/postgres"
	"github.com/gofrs/uuid"
	"gorm.io/gorm"
)

type repoPg struct {
	conn *rcpostgres.Client
}

func NewRepo(client *rcpostgres.Client) repository.Order {
	return &repoPg{conn: client}
}

func (r *repoPg) InsideTx(ctx context.Context, fn func(ctx context.Context) error) error {
	return r.conn.InsideTx(ctx, fn)
}

func (r *repoPg) Create(ctx context.Context, order entity.Order) error {
	return r.conn.
		GetDB(ctx).
		WithContext(ctx).
		Create(&order).Error
}

func (r *repoPg) GetByGUID(ctx context.Context, guid uuid.UUID) (entity.Order, error) {
	var order entity.Order

	result := r.conn.
		GetDB(ctx).
		WithContext(ctx).
		Preload("Items").
		Where("guid = ?", guid).
		First(&order)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return entity.Order{}, entity.ErrNotFound
		}
		return entity.Order{}, result.Error
	}

	return order, nil
}

func (r *repoPg) Update(ctx context.Context, order entity.Order) error {
	result := r.conn.
		GetDB(ctx).
		WithContext(ctx).
		Model(&order).
		UpdateColumns(map[string]interface{}{
			"status":     order.Status,
			"updated_at": order.UpdatedAt,
		})

	if result.Error != nil {
		return fmt.Errorf("fail to update order: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return entity.ErrNotFound
	}

	return nil
}

func (r *repoPg) Delete(ctx context.Context, guid uuid.UUID) error {
	var order entity.Order

	result := r.conn.
		GetDB(ctx).
		WithContext(ctx).
		Where("guid", guid).
		Delete(&order)

	if result.Error != nil {
		return fmt.Errorf("failed to delete: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return entity.ErrNotFound
	}

	return nil
}

func (r *repoPg) List(ctx context.Context, status *string, userGUID *uuid.UUID) ([]entity.Order, error) {
	var orders []entity.Order

	result := r.conn.
		GetDB(ctx).
		WithContext(ctx)

	if userGUID != nil {
		result = result.Where("user_guid", userGUID)
	}

	if status != nil {
		result = result.Where("status", status)
	}

	result = result.Find(&orders)

	if result.Error != nil {
		return []entity.Order{}, fmt.Errorf("failed to find rows: %w", result.Error)
	}

	return orders, nil
}

func (r *repoPg) UpdateDeliveryPrice(ctx context.Context, order entity.Order) (bool, error) {
	result := r.conn.
		GetDB(ctx).
		WithContext(ctx).
		Model(&entity.Order{}).
		Where("guid = ?", order.GUID).
		Where("status = ?", entity.OrderStatusPending).
		UpdateColumns(map[string]interface{}{
			"status":         entity.OrderStatusDeliveryCalculated,
			"delivery_price": order.DeliveryPrice,
			"updated_at":     order.UpdatedAt,
		})

	if result.Error != nil {
		return false, fmt.Errorf("UodateDelivery: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return false, nil
	}

	return true, nil
}
