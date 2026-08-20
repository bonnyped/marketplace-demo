package entity

import (
	"time"

	"github.com/gofrs/uuid"
)

const (
	tableNameOrder     = "orders"
	tableNameOrderItem = "order_items"
)

type Order struct {
	ID         int64      `gorm:"column:id;type:bigserial;autoIncrement;unique;not null"`
	GUID       uuid.UUID  `gorm:"column:guid;type:uuid;primaryKey;not null"`
	UserGUID   *uuid.UUID `gorm:"column:user_guid;type:uuid"`
	TotalPrice int64      `gorm:"column:total_price;type:bigint;not null"`
	Currency   string     `gorm:"column:currency;type:varchar;size:3;not null"`
	Status     string     `gorm:"column:status;type:varchar;size:32;not null"`
	CreatedAt  time.Time  `gorm:"column:created_at;type:timestamptz;not null"`
	UpdatedAt  time.Time  `gorm:"column:updated_at;type:timestamptz;not null"`

	Items []OrderItem `gorm:"foreignKey:OrderGUID;references:GUID"`
}

func (Order) TableName() string { return tableNameOrder }

type OrderItem struct {
	ID          int64     `gorm:"column:id;type:bigserial;autoIncrement;unique;not null"`
	GUID        uuid.UUID `gorm:"column:guid;type:uuid;primaryKey;not null"`
	OrderGUID   uuid.UUID `gorm:"column:order_guid;type:uuid;not null"`
	ProductGUID uuid.UUID `gorm:"column:product_guid;type:uuid;not null"`
	Quantity    int       `gorm:"column:quantity;type:integer;not null"`
	UnitPrice   int64     `gorm:"column:unit_price;type:bigint;not null"`
	CreatedAt   time.Time `gorm:"column:created_at;type:timestamptz;default:now();not null"`
	UpdatedAt   time.Time `gorm:"column:updated_at;type:timestamptz;default:now();not null"`
}

func (OrderItem) TableName() string { return tableNameOrderItem }

type RequestOrderCreate struct {
	UserGUID *uuid.UUID               `json:"user_guid"`
	Currency string                   `json:"currency" binding:"required,len=3"`
	Items    []RequestOrderItemCreate `json:"items"    binding:"required,min=1,dive"`
}

type RequestOrderItemCreate struct {
	ProductGUID uuid.UUID `json:"product_guid" binding:"required"`
	Quantity    int       `json:"quantity"     binding:"required,gt=0"`
	UnitPrice   int64     `json:"unit_price"   binding:"required,gt=0"`
}

type RequestOrderUpdate struct {
	Status string `json:"status" binding:"required"`
}

type RequestOrderList struct {
	Status   *string    `json:"status"    binding:"omitempty"`
	UserGUID *uuid.UUID `json:"user_guid" binding:"omitempty"`
}

type ResponseOrderCreate struct {
	GUID       uuid.UUID           `json:"guid"`
	UserGUID   *uuid.UUID          `json:"user_guid"`
	TotalPrice int64               `json:"total_price"`
	Currency   string              `json:"currency"`
	Status     string              `json:"status"`
	CreatedAt  time.Time           `json:"created_at"`
	Items      []ResponseOrderItem `json:"items"`
}

type ResponseOrderGet struct {
	GUID       uuid.UUID  `json:"guid"`
	UserGUID   *uuid.UUID `json:"user_guid"`
	Currency   string     `json:"currency"`
	TotalPrice int64      `json:"total_price"`
	Status     string     `json:"status"`
	UpdatedAt  time.Time  `json:"updated_at"`
	CreatedAt  time.Time  `json:"created_at"`

	Items []ResponseOrderItem `json:"items"`
}

type ResponseOrderUpdate struct {
	Status    string    `json:"status"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ResponseOrderItem struct {
	GUID        uuid.UUID `json:"guid"`
	ProductGUID uuid.UUID `json:"product_guid"`
	Quantity    int       `json:"quantity"`
	UnitPrice   int64     `json:"unit_price"`
}

type ResponseOrderList struct {
	Data []ResponseOrderListItem `json:"data"`
}

type ResponseOrderListItem struct {
	TotalPrice int64      `json:"total_price"`
	Currency   string     `json:"currency"`
	Status     string     `json:"status"`
	UserGUID   *uuid.UUID `json:"user_guid"`
	OrderGUID  uuid.UUID  `json:"guid"`
	UpdatedAt  time.Time  `json:"updated_at"`
	CreatedAt  time.Time  `json:"created_at"`
}
