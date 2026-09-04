package eprocessor

import (
	"context"
	"sync"

	"github.com/rs/zerolog/log"

	"github.com/bonnyped/worker-service/internal/app/entity"
	ehandler "github.com/bonnyped/worker-service/internal/app/handler/event"
	"github.com/bonnyped/worker-service/internal/app/processor"
	"github.com/bonnyped/worker-service/internal/pkg/broker"
)

type orderCreatedProc struct {
	h   ehandler.OrderCreated
	bus broker.Bus[entity.EventOrderCreated]
}

func NewOrderCreatedEventsCatcher(
	h ehandler.OrderCreated,
	bus broker.Bus[entity.EventOrderCreated],
) processor.Processor {
	return &orderCreatedProc{h, bus}
}

func (p *orderCreatedProc) StartAsync(ctx context.Context, wg *sync.WaitGroup) {
	if err := p.bus.Subscribe(ctx, wg, p.h.CallbackOrderCreated); err != nil {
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
