package eorder

import (
	"context"
	"errors"

	"github.com/rs/zerolog/log"

	"github.com/bonnyped/worker-service/internal/app/entity"
	ehandler "github.com/bonnyped/worker-service/internal/app/handler/event"
	"github.com/bonnyped/worker-service/internal/pkg/broker"
)

type handler struct{}

func NewHandler() ehandler.OrderCreated {
	return &handler{}
}

func (h *handler) CallbackOrderCreated(
	ctx context.Context, ev *entity.EventOrderCreated, _ []broker.Header,
) error {
	log.
		Info().
		EmbedObject(ev).
		Ctx(ctx).
		Msg("Получено событие order.created")

	if ev.OrderGUID == "" {
		return broker.NotCriticalError(
			errors.New("order.created: empty order_guid"),
		)
	}

	return nil
}
