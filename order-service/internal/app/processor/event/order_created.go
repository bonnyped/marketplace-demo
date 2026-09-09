package eprocessor

import (
	"context"
	"sync"

	"github.com/bonnyped/order-service/internal/app/entity"
	ehandler "github.com/bonnyped/order-service/internal/app/handler/event"
	"github.com/bonnyped/order-service/internal/app/processor"
	"github.com/bonnyped/order-service/internal/pkg/broker"
	"github.com/rs/zerolog/log"
)

type orderCalculatedProc struct {
	h   ehandler.DeliveryCalculated
	bus broker.Bus[entity.EventOrderDeliveryCalculated]
}

func NewDeliveryCalculatedEventsCatcher(
	h ehandler.DeliveryCalculated,
	bus broker.Bus[entity.EventOrderDeliveryCalculated],
) processor.Processor {
	return &orderCalculatedProc{h, bus}
}

func (p *orderCalculatedProc) StartAsync(ctx context.Context, wg *sync.WaitGroup) {
	if err := p.bus.Subscribe(ctx, wg, p.h.CallbackDeliveryCalculated); err != nil {
		log.
			Fatal().
			Err(err).
			Str("topic_name", p.bus.QueueName()).
			Msg("Не удалось подписаться на события")

		return
	}

	log.
		Info().
		Str("topic_name", p.bus.QueueName()).
		Msg("Подписка на события запрошена")
}
