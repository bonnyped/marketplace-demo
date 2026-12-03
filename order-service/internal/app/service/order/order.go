package sorder

import (
	"context"
	"fmt"
	"time"

	ccatalog "github.com/bonnyped/order-service/internal/app/client/catalog"
	"github.com/bonnyped/order-service/internal/app/entity"
	"github.com/bonnyped/order-service/internal/app/repository"
	"github.com/bonnyped/order-service/internal/app/service"
	"github.com/bonnyped/order-service/internal/pkg/broker"
	catalogv1 "github.com/bonnyped/order-service/internal/pkg/grpc/gen/catalog/v1"
	"github.com/gofrs/uuid"
	"github.com/rs/zerolog/log"
)

type srv struct {
	repoOrder       repository.Order
	catalogGrpc     ccatalog.Client
	busOrderCreated broker.Bus[entity.EventOrderCreated]
}

func NewService(repoOrder repository.Order, catalogGrpc ccatalog.Client, busOrderCreated broker.Bus[entity.EventOrderCreated]) service.Order {
	return &srv{
		repoOrder:       repoOrder,
		catalogGrpc:     catalogGrpc,
		busOrderCreated: busOrderCreated,
	}
}

func (s *srv) Create(ctx context.Context, req entity.RequestOrderCreate) (entity.Order, error) {
	var err error

	guids := make([]string, len(req.Items))

	for idx, item := range req.Items {
		guids[idx] = item.ProductGUID.String()
	}

	productsResp, err := s.catalogGrpc.GetProducts(ctx, &catalogv1.GetProductsRequest{
		Guids: guids,
	})
	if err != nil {
		return entity.Order{}, err
	}
	if len(productsResp.MissingGuids) > 0 {
		return entity.Order{}, entity.ErrIncorrectParameters
	}

	prices := make(map[string]int64)
	for _, product := range productsResp.Products {
		prices[product.Guid] = product.GetPrice()
	}

	for _, item := range req.Items {
		if _, found := prices[item.ProductGUID.String()]; !found {
			return entity.Order{}, entity.ErrIncorrectParameters
		}
	}

	var totalPrice int64
	orderGUID := uuid.Must(uuid.NewV4())
	items := make([]entity.OrderItem, len(req.Items))
	now := time.Now()

	for idx, item := range req.Items {
		catalogPrice := prices[item.ProductGUID.String()]
		totalPrice += int64(item.Quantity) * catalogPrice

		items[idx] = entity.OrderItem{
			GUID:        uuid.Must(uuid.NewV4()),
			OrderGUID:   orderGUID,
			ProductGUID: item.ProductGUID,
			Quantity:    item.Quantity,
			UnitPrice:   catalogPrice,
			CreatedAt:   now,
			UpdatedAt:   now,
		}
	}

	order := entity.Order{
		GUID:       orderGUID,
		UserGUID:   req.UserGUID,
		TotalPrice: totalPrice,
		Currency:   req.Currency,
		Status:     entity.OrderStatusPending,
		CreatedAt:  now,
		UpdatedAt:  now,
		Items:      items,
	}

	if err = s.repoOrder.Create(ctx, order); err != nil {
		return entity.Order{}, fmt.Errorf("fail to create order: %w", err)
	}

	var userGUID *string

	if order.UserGUID != nil {
		value := order.UserGUID.String()
		userGUID = &value
	}

	eventItems := make([]entity.EventOrderCreatedItem, len(order.Items))

	for i, item := range order.Items {
		eventItems[i] = entity.EventOrderCreatedItem{
			ProductGUID: item.ProductGUID.String(),
			Quantity:    item.Quantity,
			UnitPrice:   item.UnitPrice,
		}
	}

	ev := entity.EventOrderCreated{
		OrderGUID:  order.GUID.String(),
		UserGUID:   userGUID,
		Currency:   order.Currency,
		TotalPrice: order.TotalPrice,
		Items:      eventItems,
		CreatedAt:  order.CreatedAt.UTC().Format(time.RFC3339),
	}

	if err := s.busOrderCreated.Send(
		ctx,
		&ev,
		entity.BrokerHeaderOrderCreatedType(),
		entity.BrokerHeaderOrderCreatedEventID(),
	); err != nil {
		log.Error().
			Err(err).
			EmbedObject(ev).
			Msg("failed to publish order.created")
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

func (s *srv) UpdateDeliveryPrice(ctx context.Context, guid uuid.UUID, calculatedPrice int64) error {
	var (
		err     error
		updated bool
	)

	err = s.repoOrder.InsideTx(ctx, func(ctx context.Context) error {
		updated, err = s.repoOrder.UpdateDeliveryPrice(ctx, entity.Order{
			GUID:          guid,
			DeliveryPrice: calculatedPrice,
			UpdatedAt:     time.Now(),
		})
		if err != nil {
			return fmt.Errorf("UpdateDeliveryPrice: %w", err)
		}

		return nil
	})

	if err != nil {
		return fmt.Errorf("update delivery price failed: %w", err)
	} else {
		if !updated {
			log.Warn().
				Str("rows affected:", "0").
				Send()
		} else {
			log.Info().
				Str("updated order:", guid.String()).
				Send()
		}
	}

	return nil
}
