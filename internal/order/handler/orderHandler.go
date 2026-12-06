package handler

import (
	"context"
	"encoding/json"
	"first-go/internal/order/dto/request"
	"first-go/internal/order/model"
	"first-go/internal/order/repository"
	"first-go/pkg"
	"net/http"
	"time"
	"uuid"

	"gorm.io/datatypes"
)

type OrderHandler struct {
	orderRepository *repository.OrderRepository
}

var orderHandler *OrderHandler

func NewOrderHandler(orderRepository *repository.OrderRepository) *OrderHandler {

	if orderHandler == nil {
		orderHandler = &OrderHandler{
			orderRepository: orderRepository,
		}
	}
	return orderHandler
}

func (o *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	w.Header().Set("Content-Type", "application/json")

	var createOrderRequest request.CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&createOrderRequest); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(&pkg.ResponseDto{
			Success: false,
			Errors:  []string{err.Error()},
			Data:    map[string]interface{}{},
		})
		return
	}

	orderModel := &model.Order{
		OrderNumber: uuid.New(),
	}

	var totalPrice float64
	var orderItems []map[string]interface{}

	for _, item := range createOrderRequest.OrderItems {

		if item.Quantity == nil || item.Price == nil {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(&pkg.ResponseDto{
				Success: false,
				Errors:  []string{"Quantity and price are required for each order item"},
				Data:    map[string]interface{}{},
			})
			return
		}
		itemTotal := *item.Price * float64(*item.Quantity)

		totalPrice += itemTotal

		orderItems = append(orderItems, map[string]interface{}{
			"product_id": item.ProductId,
			"quantity":   *item.Quantity,
			"price":      *item.Price,
		})
	}
	orderModel.TotalPrice = &totalPrice

	orderItemsJSONBytes, err := json.Marshal(orderItems)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(&pkg.ResponseDto{
			Success: false,
			Errors:  []string{err.Error()},
			Data:    map[string]interface{}{},
		})
		return
	}
	orderItemsJSON := datatypes.JSON(orderItemsJSONBytes)
	orderModel.OrderItems = &orderItemsJSON

	if err := o.orderRepository.Create(ctx, orderModel); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(&pkg.ResponseDto{
			Success: false,
			Errors:  []string{err.Error()},
			Data:    map[string]interface{}{},
		})
		return
	}

	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(&pkg.ResponseDto{
		Success: true,
		Errors:  []string{},
		Data: map[string]interface{}{
			"order_number": orderModel.OrderNumber,
			"total_price":  *orderModel.TotalPrice,
			"order_items":  *orderModel.OrderItems,
		},
	})
}
