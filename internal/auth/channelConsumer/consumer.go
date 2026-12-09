package channelconsumer

import (
	"first-go/internal/auth/dto/response"
	"fmt"
)

var LoginWithPasswordChannel = make(chan response.LoginForEmailVerificationResponseDto)

var LoginWithPhoneNumberChannel = make(chan response.LoginForPhoneNumberVerificationResponseDto)

func AuthConsumer() {
	for {
		select {
		case rsp := <-LoginWithPasswordChannel:
			fmt.Println(rsp)

		case rsp := <-LoginWithPhoneNumberChannel:
			fmt.Println(rsp)

		}
	}

}
