package handler

import (
	"context"
	"encoding/json"
	"errors"
	channelconsumer "first-go/internal/auth/channelConsumer"
	"first-go/internal/auth/dto/request"
	"first-go/internal/auth/dto/response"
	"first-go/internal/auth/model"
	"first-go/internal/auth/repository"
	"first-go/pkg"
	"net/http"
	"time"

	"gorm.io/gorm"
)

type AuthHandler struct {
	authRepository *repository.AuthRepository
}

var authHandler *AuthHandler

func NewAuthHandler(authRepo *repository.AuthRepository) *AuthHandler {

	if authHandler == nil {
		authHandler = &AuthHandler{
			authRepository: authRepo,
		}
	}
	go channelconsumer.AuthConsumer()
	return authHandler
}

func (r *AuthHandler) CreateUser(w http.ResponseWriter, h *http.Request) {
	h.Header.Set("Content-Type", "application/json")
	ctx, cancel := context.WithTimeout(h.Context(), time.Second*5)

	defer cancel()

	var responseDto *request.CreateUserRequestDto

	if err := json.NewDecoder(h.Body).Decode(&responseDto); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(&pkg.ResponseDto{
			Success: false,
			Errors:  []string{err.Error()},
			Data:    map[string]interface{}{},
		})
		return
	}

	if err := r.authRepository.CreateUser(ctx, &model.User{
		RoleId:   responseDto.RoleId,
		Phone:    responseDto.PhoneNumber,
		Name:     responseDto.Name,
		Password: responseDto.Password,
		Email:    responseDto.Email,
	}); err != nil {

		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(&pkg.ResponseDto{
			Success: false,
			Errors:  []string{err.Error()},
			Data:    map[string]interface{}{},
		})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(&pkg.ResponseDto{
		Success: true,
		Errors:  []string{},
		Data: map[string]interface{}{
			"Phone": responseDto.PhoneNumber,
			"Name":  responseDto.Name,
			"Email": responseDto.Email,
		},
	})
}

func (r *AuthHandler) LoginForEmailVerification(w http.ResponseWriter, h *http.Request) {

	h.Header.Set("Content-Type", "application/json")
	var requestDto *request.LoginForEmailVerificationRequestDto

	if err := json.NewDecoder(h.Body).Decode(&requestDto); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	err := r.authRepository.UserVerificationWithPassword(h.Context(), &requestDto.Password, &requestDto.Email)

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			json.NewEncoder(w).Encode(&pkg.ResponseDto{
				Success: false,
				Data:    map[string]interface{}{},
				Errors:  []string{"Kullanıcı Bulunamadı"},
			})
			return
		}
		json.NewEncoder(w).Encode(&pkg.ResponseDto{
			Success: false,
			Data:    map[string]interface{}{},
			Errors:  []string{err.Error()},
		})
		return
	}

	accesstoken, err := pkg.GenerateAccessToken(requestDto.Email, 1)
	refreshtoken, err := pkg.GenerateRefreshToken()
	responseData := &response.LoginForEmailVerificationResponseDto{
		AccessToken:         accesstoken,
		RefreshToken:        *refreshtoken,
		AccessTokenLifeTime: time.Now().Add(50 * time.Second),
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(&pkg.ResponseDto{
		Success: true,
		Data:    *responseData,
		Errors:  []string{},
	})

	channelconsumer.LoginWithPasswordChannel <- *responseData

}

func (r *AuthHandler) LoginForPhoneNumberVerification(w http.ResponseWriter, h *http.Request) {

	h.Header.Set("Content-Type", "application/json")
	var requestDto request.LoginForPhoneNumberVerificationRequestDto

	if err := json.NewDecoder(h.Body).Decode(&requestDto); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(&pkg.ResponseDto{
			Success: false,
			Data:    map[string]interface{}{},
			Errors:  []string{err.Error()},
		})
	}

	userHashCode, err := r.authRepository.UserVerificationWithPhoneNumber(h.Context(), &requestDto.PhoneNumber)

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(&pkg.ResponseDto{
			Success: false,
			Data:    map[string]interface{}{},
			Errors:  []string{err.Error()},
		})
		return
	}

	responseData := &response.LoginForPhoneNumberVerificationResponseDto{
		HashCode:    userHashCode.HashCode.String(),
		PhoneNumber: requestDto.PhoneNumber,
	}
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(&pkg.ResponseDto{
		Success: true,
		Data:    *responseData,
		Errors:  []string{},
	}); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(&pkg.ResponseDto{
			Success: false,
			Data:    map[string]interface{}{},
			Errors:  []string{err.Error()},
		})
		return
	}

	channelconsumer.LoginWithPhoneNumberChannel <- *responseData

	time.AfterFunc(1*time.Minute, func() {
		r.authRepository.TtlUserHashCode(userHashCode.HashCode)
	})
}

func (r *AuthHandler) UserHashCodeWithPhoneNumberHandler(w http.ResponseWriter, h *http.Request) {
	h.Header.Set("Content-Type", "application/json")

	var requestDto request.UserHashCodeWithPhoneNumberRequestDto
	err := json.NewDecoder(h.Body).Decode(&requestDto)

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(&pkg.ResponseDto{
			Success: false,
			Data:    map[string]interface{}{},
			Errors:  []string{err.Error()},
		})
		return
	}
	phoneNumber := r.authRepository.UserHashCodeWithPhoneNumber(requestDto.HashCode, requestDto.PhoneNumber)

	if phoneNumber == nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(&pkg.ResponseDto{
			Success: false,
			Data:    map[string]interface{}{},
			Errors:  []string{"Found"},
		})
		return
	}

	accesstoken, err := pkg.GenerateAccessToken("email", 1)
	refreshtoken, err := pkg.GenerateRefreshToken()
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(&pkg.ResponseDto{
			Success: false,
			Data:    map[string]interface{}{},
			Errors:  []string{err.Error()},
		})
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(&pkg.ResponseDto{
		Success: true,
		Data: response.LoginForEmailVerificationResponseDto{
			AccessToken:         accesstoken,
			RefreshToken:        *refreshtoken,
			AccessTokenLifeTime: time.Now().Add(50 * time.Second),
		},
		Errors: []string{},
	})
}
