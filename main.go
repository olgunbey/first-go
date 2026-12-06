package main

import "fmt"

type Email string

type Phone string

type Validator interface {
	Validate() bool
}

func (e Email) Validate() bool {
	return len(e) > 5
}

func (p Phone) Validate() bool {
	return len(p) == 10
}

func Check(v Validator) {
	fmt.Println(v.Validate())
}

func main() {
	email := Email("test@example.com")
	phone := Phone("1234567890")
	Check(email)
	Check(phone)
}
