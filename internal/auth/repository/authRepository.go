package repository

import (
	"context"
	"errors"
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

func (r *AuthRepository) UserHashCodeWithPhoneNumber(hashCode uuid.UUID, phoneNumber string) *string {

	var userHashCode model.UserHashCode
	err := r.gormDB.Where("phone_number = ? and hash_code = ?", phoneNumber, hashCode).Take(&userHashCode).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
	}
	return &userHashCode.PhoneNumber
}

func (r *AuthRepository) TtlUserHashCode(hashCode uuid.UUID) {

	r.gormDB.Where("hash_Code = ?", hashCode).Delete(&model.UserHashCode{})
}
