package ehandler

import (
	"context"

	"github.com/bonnyped/order-service/internal/app/entity"
	"github.com/bonnyped/order-service/internal/pkg/broker"
)

type DeliveryCalculated interface {
	CallbackDeliveryCalculated(
		ctx context.Context,
		ev *entity.EventOrderDeliveryCalculated,
		headers []broker.Header,
	) error
}
