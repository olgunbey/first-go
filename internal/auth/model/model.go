package model

import (
	"time"
	"uuid"
)

type User struct {
	Id        int     `json:"id"`
	RoleId    int     `json:"role_id"`
	Name      string  `json:"name"`
	Email     *string `json:"email"`
	Phone     *string `json:"phone"`
	Password  *string `json:"password"`
	IsDeleted bool    `json:"is_deleted"`
}

type UserHashCode struct {
	Id               int       `json:"id"`
	PhoneNumber      string    `json:"phone_number"`
	HashCode         uuid.UUID `json:"hash_code"`
	VerificationCode string    `json:"verification_code"`
	CreatedDate      time.Time `gorm:"autoCreatedTime"`
	Expiration       time.Time
}
