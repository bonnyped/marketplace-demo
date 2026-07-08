package entity

import (
	"time"

	"github.com/gofrs/uuid"
	"github.com/uptrace/bun"
)

type Category struct {
	bun.BaseModel `bun:"table:category,alias:ctg"`

	ID        int64     `bun:"id,autoincrement,notnull,unique"`
	GUID      uuid.UUID `bun:"guid,type:uuid,pk,default:gen_random_uuid()"`
	Name      string    `bun:"name,type:varchar(255),notnull,unique"`
	CreatedAt time.Time `bun:"created_at,type:timestamptz,notnull,default:current_timestamp"`
	UpdatedAt time.Time `bun:"updated_at,type:timestamptz,notnull,default:current_timestamp"`
}
