package pkg

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

func CreateVerificationCode() (string, error) {

	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%06d", n.Int64()/1000) + "-" +
		fmt.Sprintf("%03d", n.Int64()%1000), nil
}
