package entity

import (
	"time"

	"github.com/gofrs/uuid"
	"github.com/uptrace/bun"
)

type Product struct {
	bun.BaseModel `bun:"table:product,alias:pdt"`

	ID           int64     `bun:"id,autoincrement,notnull,unique"`
	GUID         uuid.UUID `bun:"guid,type:uuid,pk,default:gen_random_uuid()"`
	Name         string    `bun:"name,type:varchar(255),notnull,unique"`
	Description  *string   `bun:"description"`
	Price        int64     `bun:"price,notnull"`
	CategoryGUID uuid.UUID `bun:"category_guid,type:uuid,notnull"`
	CreatedAt    time.Time `bun:"created_at,type:timestamptz,notnull,default:current_timestamp"`
	UpdatedAt    time.Time `bun:"updated_at,type:timestamptz,notnull,default:current_timestamp"`

	Category *Category `bun:"rel:belongs-to,join:category_guid=guid"`
}
