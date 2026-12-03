package eorder

import (
	"context"
	"errors"
	"fmt"

	"github.com/bonnyped/order-service/internal/app/entity"
	ehandler "github.com/bonnyped/order-service/internal/app/handler/event"
	"github.com/bonnyped/order-service/internal/app/service"
	"github.com/bonnyped/order-service/internal/pkg/broker"
	"github.com/gofrs/uuid"
	"github.com/rs/zerolog/log"
)

type handler struct {
	delivery service.Order
}

func NewHandler(delivery service.Order) ehandler.DeliveryCalculated {
	return &handler{delivery: delivery}
}

func (h *handler) CallbackDeliveryCalculated(
	ctx context.Context,
	ev *entity.EventOrderDeliveryCalculated,
	_ []broker.Header,
) error {
	var err error

	log.Info().
		Ctx(ctx).
		EmbedObject(ev).
		Msg("Получено событие order.delivery.calculated")

	if ev.OrderGUID == "" {
		return broker.NotCriticalError(fmt.Errorf("order.delivery.calculated: empty order_guid"))
	}

	guid, err := uuid.FromString(ev.OrderGUID)
	if err != nil {
		return fmt.Errorf("%w: %s", broker.NotCriticalError(err), err.Error())
	}

	err = h.delivery.UpdateDeliveryPrice(ctx, guid, ev.DeliveryPrice)
	if err != nil {
		if errors.Is(err, entity.ErrIncorrectParameters) {
			return fmt.Errorf("%w: %s", broker.NotCriticalError(err), err.Error())
		}

		return fmt.Errorf("order.delivery.calculated: %w", err)
	}

	return nil
}
