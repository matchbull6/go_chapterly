package auth

import (
	"crypto/rand"
	"crypto/sha256"
)

func newSessionToken() string {
	return rand.Text()
}

func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}
