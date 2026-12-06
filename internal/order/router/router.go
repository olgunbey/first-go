package router

import (
	"first-go/internal/order/handler"
	"first-go/internal/order/model"
	"first-go/internal/order/repository"
	"log"
	"net/http"

	"github.com/go-chi/chi"
	"gorm.io/gorm"
)

func NewOrderRouter(gorm *gorm.DB) {

	if err := gorm.AutoMigrate(&model.Order{}); err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}
	orderRepository := repository.NewOrderRepository(gorm)
	orderHandler := handler.NewOrderHandler(orderRepository)

	r := chi.NewRouter()

	r.Route("/order", func(r chi.Router) {
		r.Post("/createOrder", orderHandler.CreateOrder)
	})

	http.ListenAndServe(":80", r)

}
