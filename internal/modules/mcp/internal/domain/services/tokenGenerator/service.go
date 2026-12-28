package tokenGenerator

import (
	"crypto/rand"
	"math/big"
)

const (
	tokenLength   = 50
	tokenAlphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
)

func Generate() (string, error) {
	result := make([]byte, tokenLength)
	alphabetLen := big.NewInt(int64(len(tokenAlphabet)))

	for index := range result {
		n, err := rand.Int(rand.Reader, alphabetLen)

		if err != nil {
			return "", err
		}

		result[index] = tokenAlphabet[n.Int64()]
	}

	return string(result), nil
}
