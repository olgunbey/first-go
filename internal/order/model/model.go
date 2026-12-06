package model

import (
	"uuid"

	"gorm.io/datatypes"
)

type Order struct {
	Id          *int            `json:"id"`
	OrderNumber uuid.UUID       `json:"order_number"`
	TotalPrice  *float64        `json:"total_price"`
	UserId      *int            `json:"user_id"`
	IsDeleted   *bool           `json:"is_deleted"`
	OrderStatus *string         `json:"order_status"`
	OrderItems  *datatypes.JSON `gorm:"type:jsonb" json:"order_items"`
}

const (
	OrderStatusPending   = "pending"
	OrderStatusCompleted = "completed"
	OrderStatusCancelled = "cancelled"
	OrderStatusFailed    = "failed"
	OrderStatusDelivered = "delivered"
	OrderStatusReceived  = "received"
)
