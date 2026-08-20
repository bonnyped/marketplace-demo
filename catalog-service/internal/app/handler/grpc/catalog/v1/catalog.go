package ghcatalogv1

import (
	"context"

	"github.com/gofrs/uuid"

	"github.com/bonnyped/catalog-service/internal/app/entity"
	"github.com/bonnyped/catalog-service/internal/app/mapper"
	mcatv1 "github.com/bonnyped/catalog-service/internal/app/mapper/catalog/v1"
	"github.com/bonnyped/catalog-service/internal/app/service"
	catalogv1 "github.com/bonnyped/catalog-service/internal/pkg/grpc/gen/catalog/v1"
)

type handler struct {
	catalogv1.UnimplementedCatalogServiceServer
	srv service.Product
}

func NewHandler(srv service.Product) catalogv1.CatalogServiceServer {
	return &handler{srv: srv}
}

func (h *handler) GetProduct(ctx context.Context, req *catalogv1.GetProductRequest) (*catalogv1.GetProductResponse, error) {
	var (
		err  error
		guid uuid.UUID
	)
	raw := req.GetGuid()

	if guid, err = uuid.FromString(raw); err != nil {
		return &catalogv1.GetProductResponse{}, mapper.ErrorToGRPC(entity.ErrIncorrectParameters)
	}

	products, err := h.srv.GetByGUIDs(ctx, []uuid.UUID{guid})
	if err != nil {
		return &catalogv1.GetProductResponse{}, mapper.ErrorToGRPC(err)
	}

	if len(products) == 0 {
		return &catalogv1.GetProductResponse{}, mapper.ErrorToGRPC(entity.ErrNotFound)
	}

	return &catalogv1.GetProductResponse{
		Product: mcatv1.ProductToProto(products[0]),
	}, nil
}

func (h *handler) GetProducts(ctx context.Context, req *catalogv1.GetProductsRequest) (*catalogv1.GetProductsResponse, error) {
	var err error

	strGuids := req.GetGuids()
	if len(strGuids) == 0 {
		return &catalogv1.GetProductsResponse{}, nil
	}

	guids := make([]uuid.UUID, len(strGuids))

	for idx, guid := range strGuids {
		if guids[idx], err = uuid.FromString(guid); err != nil {
			return &catalogv1.GetProductsResponse{}, mapper.ErrorToGRPC(entity.ErrIncorrectParameters)
		}
	}

	products, err := h.srv.GetByGUIDs(ctx, guids)
	if err != nil {
		return &catalogv1.GetProductsResponse{}, mapper.ErrorToGRPC(err)
	}

	protoProds := make([]*catalogv1.Product, len(products))
	foundGUIDs := make(map[uuid.UUID]struct{}, len(products))
	for idx, product := range products {
		protoProds[idx] = mcatv1.ProductToProto(product)
		foundGUIDs[product.GUID] = struct{}{}
	}

	missingGUIDs := make([]string, 0)
	for _, guid := range guids {
		if _, found := foundGUIDs[guid]; !found {
			missingGUIDs = append(missingGUIDs, guid.String())
		}
	}

	return &catalogv1.GetProductsResponse{
		Products:     protoProds,
		MissingGuids: missingGUIDs,
	}, nil
}
