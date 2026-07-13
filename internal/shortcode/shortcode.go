package shortcode

import (
	"crypto/rand"
	"math/big"
)

const alpha = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func Generate(length int) (string, error) {
	code := make([]byte, length)
	alphaLen := big.NewInt(int64(len(alpha)))
	for i := range code {
		n, err := rand.Int(rand.Reader, alphaLen)
		if err != nil {
			return "", err
		}
		code[i] = alpha[n.Int64()]
	}
	return string(code), nil
}
