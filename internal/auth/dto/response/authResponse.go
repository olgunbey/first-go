package response

import "time"

type LoginForEmailVerificationResponseDto struct {
	AccessToken         string
	RefreshToken        string
	AccessTokenLifeTime time.Time
}

type LoginForPhoneNumberVerificationResponseDto struct {
	PhoneNumber string
	HashCode    string
}
