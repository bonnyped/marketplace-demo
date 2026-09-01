package broker

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/IBM/sarama"
	"github.com/gofrs/uuid"
	"github.com/rs/zerolog/log"

	"github.com/bonnyped/catalog-service/internal/pkg/broker/codec"
)

var _ Bus[any] = (*kafkaBus[any])(nil)

const (
	consumeBackoffInitial = 500 * time.Millisecond
	consumeBackoffMax     = 30 * time.Second
	consumeMaxRetries     = 5
)

type EventIdGetter interface {
	EventId() string
}

type kafkaBus[T any] struct {
	client        *KafkaClient
	codec         codec.Codec[T]
	topic         string
	consumerGroup string
	consumer      sarama.ConsumerGroup
}

func NewBus[T any](client *KafkaClient, c codec.Codec[T], topic, consumerGroup string) (Bus[T], error) {
	err := errors.New("bus error")

	if client == nil || topic == "" {
		return nil, err
	}

	group := Coalesce(consumerGroup, client.DefaultConsumerGroup())
	if group == "" {
		return nil, err
	}
	return &kafkaBus[T]{
		client:        client,
		codec:         c,
		topic:         topic,
		consumerGroup: group,
	}, nil
}

func MustKafkaBus[T any](client *KafkaClient, c codec.Codec[T], topic, consumerGroup string) Bus[T] {
	bus, err := NewBus(client, c, topic, consumerGroup)
	if err != nil {
		log.Fatal().
			Err(err).
			Str("topic", topic).
			Send()

		return nil
	}

	return bus
}

func getEventId[T any](v *T) string {
	if value, ok := any(v).(EventIdGetter); ok && value.EventId() != "" {
		return value.EventId()
	}
	return uuid.Must(uuid.NewV4()).String()
}

func (b *kafkaBus[T]) Send(_ context.Context, msg *T, headers ...Header) error {
	encoded, err := b.codec.Encode(msg)
	if err != nil {
		return fmt.Errorf("send: %w", err)
	}

	key := getEventId(msg)

	saramaMsg := &sarama.ProducerMessage{
		Topic: b.topic,
		Key:   sarama.StringEncoder(key),
		Value: sarama.ByteEncoder(encoded),
	}
	if len(headers) > 0 {
		saramaHeaders := make([]sarama.RecordHeader, len(headers))
		for idx, h := range headers {
			saramaHeaders[idx] = sarama.RecordHeader{
				Key:   []byte(h.Key),
				Value: []byte(h.Value),
			}
		}

		saramaMsg.Headers = saramaHeaders
	}

	if _, _, err = b.client.Producer().SendMessage(saramaMsg); err != nil {
		return fmt.Errorf("send massage: %w", err)
	}

	return nil
}

func (b *kafkaBus[T]) QueueName() string {
	return b.topic
}

func (b *kafkaBus[T]) Subscribe(ctx context.Context, wg *sync.WaitGroup, handler MessageHandler[T]) error {
	consumer, err := b.client.NewConsumerGroup(b.consumerGroup)
	if err != nil {
		return fmt.Errorf("broker: create consumer group %q: %w", b.consumerGroup, err)
	}
	b.consumer = consumer

	h := &consumerGroupHandler[T]{codec: b.codec, handler: handler, topic: b.topic}

	if wg != nil {
		wg.Add(1)
	}

	go func() {
		for err := range consumer.Errors() {
			log.Warn().Err(err).Str("topic", b.topic).Msg("consumer group error")
		}
	}()

	go func() {
		if wg != nil {
			defer wg.Done()
		}
		defer func() {
			if err := consumer.Close(); err != nil && !errors.Is(err, sarama.ErrClosedClient) {
				log.Error().Err(err).Str("topic", b.topic).Msg("failed to close consumer group")
			}
		}()

		backoff := consumeBackoffInitial
		fails := 0
		for {
			err := consumer.Consume(ctx, []string{b.topic}, h)
			if ctx.Err() != nil {
				return
			}
			if err == nil {
				backoff = consumeBackoffInitial
				fails = 0

				continue
			}

			fails++
			if fails >= consumeMaxRetries {
				log.Fatal().Msg("subscribe: fails >= consumeMaxRetries")
			} else {
				log.Warn().Msg("subscribe: wait for backoff")

				select {
				case <-ctx.Done():
					return
				case <-time.After(backoff):
				}

				backoff = min(backoff*2, consumeBackoffMax)
			}
		}
	}()

	return nil
}

type consumerGroupHandler[T any] struct {
	codec   codec.Codec[T]
	handler MessageHandler[T]
	topic   string
}

func (h *consumerGroupHandler[T]) Setup(sarama.ConsumerGroupSession) error   { return nil }
func (h *consumerGroupHandler[T]) Cleanup(sarama.ConsumerGroupSession) error { return nil }

func (h *consumerGroupHandler[T]) ConsumeClaim(
	session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim,
) error {
	ctx := session.Context()
	defer session.Commit()
	for {
		// TODO:
		select {
		case <-ctx.Done():
			return nil
		case msg, ok := <-claim.Messages():
			if !ok {
				return nil
			} else {
				if err := h.process(ctx, session, msg); err != nil {
					return err
				}
			}
		}
	}
}

func (h *consumerGroupHandler[T]) process(
	ctx context.Context, session sarama.ConsumerGroupSession, msg *sarama.ConsumerMessage,
) error {
	decoded, err := h.codec.Decode(msg.Value)
	if err != nil {
		log.Error().Err(err).Msg("failed to decode message")
		session.MarkMessage(msg, "")
		return nil

	}

	headers := make([]Header, len(msg.Headers))
	for idx, h := range msg.Headers {
		headers[idx] = Header{Key: string(h.Key), Value: string(h.Value)}
	}

	err = h.handler(ctx, decoded, headers)
	if err != nil {
		if IsNotCriticalError(err) {
			log.Warn().Err(err).Msg("skipping after non-critical error")
			session.MarkMessage(msg, "")
			return nil
		}

		log.Error().Err(err).Msg("message handler failed")
		return err
	}
	session.MarkMessage(msg, "")

	return nil
}

func (b *kafkaBus[T]) Close() error {
	if b.consumer != nil {
		err := b.consumer.Close()

		return err
	}

	return nil
}
