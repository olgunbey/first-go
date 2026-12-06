package repository

import (
	"context"
	"first-go/internal/order/model"

	"gorm.io/gorm"
)

type OrderRepository struct {
	db *gorm.DB
}

var orderRepository *OrderRepository

func NewOrderRepository(db *gorm.DB) *OrderRepository {
	if orderRepository == nil {
		orderRepository = &OrderRepository{
			db: db,
		}
	}
	return orderRepository
}

func (r *OrderRepository) Create(ctx context.Context, order *model.Order) error {
	return r.db.WithContext(ctx).Create(order).Error
}
