package ccatalog

import (
	"context"

	catalogv1 "github.com/bonnyped/order-service/internal/pkg/grpc/gen/catalog/v1"
)

type Client interface {
	Ping(context.Context) error
	GetProduct(ctx context.Context, in *catalogv1.GetProductRequest) (*catalogv1.GetProductResponse, error)
	GetProducts(ctx context.Context, in *catalogv1.GetProductsRequest) (*catalogv1.GetProductsResponse, error)
}
