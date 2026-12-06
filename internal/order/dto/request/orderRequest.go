package request

type CreateOrderRequest struct {
	UserId     int
	OrderItems []OrderItemsRequest
}

type OrderItemsRequest struct {
	ProductId int
	Quantity  *int
	Price     *float64
}
