package router

import (
	"first-go/internal/auth/handler"
	"first-go/internal/auth/repository"
	"net/http"

	"github.com/go-chi/chi"
	"gorm.io/gorm"
)

func NewAuthRoter(gorm *gorm.DB) {

	authRepository := repository.NewAuthRepository(gorm)
	authHandler := handler.NewAuthHandler(authRepository)

	r := chi.NewRouter()

	r.Route("/auth", func(r chi.Router) {
		r.Post("/createUser", authHandler.CreateUser)
		r.Post("/loginForEmail", authHandler.LoginForEmailVerification)
		r.Post("/verificationForPhoneNumber", authHandler.LoginForPhoneNumberVerification)
		r.Post("/loginWithPhoneNumber", authHandler.UserHashCodeWithPhoneNumberHandler)
	})

	http.ListenAndServe(":81", r)

}
