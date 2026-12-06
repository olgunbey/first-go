package request

type CreateUserRequestDto struct {
	Name        string
	PhoneNumber *string
	Password    *string
	Email       *string
	RoleId      int
}

type LoginForEmailVerificationRequestDto struct {
	Email    string
	Password string
}

type LoginForPhoneNumberVerificationRequestDto struct {
	PhoneNumber string
}
