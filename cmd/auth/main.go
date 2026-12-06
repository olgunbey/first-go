package main

import (
	"first-go/internal/auth/model"
	"first-go/internal/auth/router"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {

	db, err := gorm.Open(postgres.Open("host=localhost user=olgunbey database=postgres port=5432"), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	if err := db.AutoMigrate(&model.User{}, &model.UserHashCode{}); err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}
	router.NewAuthRoter(db)
}
