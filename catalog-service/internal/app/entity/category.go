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

type RequestCategoryCreate struct {
	Name string `json:"name"`
}

func (r RequestCategoryCreate) Validate() error {
	if r.Name == "" {
		return ErrIncorrectParameters
	}
	return nil
}

type RequestCategoryUpdate struct {
	Name string `json:"name"`
}

func (r RequestCategoryUpdate) Validate() error {
	if r.Name != "" && len(r.Name) < 2 {
		return ErrIncorrectParameters
	}
	return nil
}

type ResponseCategoryCreate struct {
	GUID      uuid.UUID `json:"guid"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type ResponseCategoryUpdate struct {
	GUID      uuid.UUID `json:"guid"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ResponseCategoryList struct {
	Data []ResponseCategoryListItem `json:"data"`
}

type ResponseCategoryListItem struct {
	GUID      uuid.UUID `json:"guid"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
