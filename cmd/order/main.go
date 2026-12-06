package main

import (
	"log"

	"first-go/internal/order/router"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {

	db, err := gorm.Open(postgres.Open("host=localhost user=olgunbey database=postgres port=5432"), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}
	router.NewOrderRouter(db)

}
