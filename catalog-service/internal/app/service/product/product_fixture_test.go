package sproduct

import (
	"time"

	"github.com/bonnyped/catalog-service/internal/app/entity"
	"github.com/bonnyped/catalog-service/internal/pkg/testutil"
	"github.com/gofrs/uuid"
)

func newProductFixture() entity.Product {
	return entity.Product{
		GUID:         uuid.Must(uuid.NewV4()),
		Name:         "old name",
		Description:  testutil.PtrString("old description"),
		Price:        32,
		CategoryGUID: uuid.Must(uuid.NewV4()),
		UpdatedAt:    time.Time{},
	}
}
