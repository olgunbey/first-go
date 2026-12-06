package repository

import (
	"context"
	"first-go/internal/auth/model"
	"first-go/pkg"
	"time"
	"uuid"

	"gorm.io/gorm"
)

type AuthRepository struct {
	gormDB *gorm.DB
}

func NewAuthRepository(gormDB *gorm.DB) *AuthRepository {
	return &AuthRepository{
		gormDB: gormDB,
	}
}

func (r *AuthRepository) CreateUser(ctx context.Context, user *model.User) error {
	return r.gormDB.WithContext(ctx).Create(user).Error
}

func (r *AuthRepository) UserVerificationWithPassword(ctx context.Context, password *string, email *string) error {

	var user model.User

	return r.gormDB.WithContext(ctx).
		Where("password = ? AND email = ?", password, email).
		Take(&user).Error
}

func (r *AuthRepository) UserVerificationWithPhoneNumber(ctx context.Context, phoneNumber *string) (*model.UserHashCode, error) {

	var user model.User

	if err := r.gormDB.WithContext(ctx).
		Where("phone = ?", phoneNumber).
		Take(&user).Error; err != nil {
		return nil, err
	}

	code, err := pkg.CreateVerificationCode()

	if err != nil {
		return nil, err
	}

	userHashCode := model.UserHashCode{
		PhoneNumber:      *phoneNumber,
		HashCode:         uuid.New(),
		VerificationCode: code,
		Expiration:       time.Now().Add(50 * time.Second),
	}
	if err := r.gormDB.WithContext(ctx).Create(&userHashCode).Error; err != nil {
		return nil, err
	}

	return &userHashCode, nil
}
