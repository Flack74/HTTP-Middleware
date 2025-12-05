package utils

import (
	"crypto/rand"
	"encoding/hex"
)

var API_KEY = GenerateAPIkey()

func GenerateAPIkey() string {
	bytes := make([]byte, 16) // 16 bytes = 32 hex chars
	_, err := rand.Read(bytes)
	if err != nil {
		panic(err)
	}
	return hex.EncodeToString(bytes)
}
