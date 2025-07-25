package utils

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/base64"
)

func HashPassword(pwd string) string {
	hash := sha256.Sum256([]byte(pwd))
	return hex.EncodeToString(hash[:])
}

func Encode(data string) string {
	key := byte(0xAA)
	encoded := make([]byte, len(data))
	for i := range data {
		encoded[i] = data[i] ^ key
	}
	return base64.RawURLEncoding.EncodeToString(encoded) // URL-safe, no padding
}


func Decode(data string) string {
	raw, err := base64.RawURLEncoding.DecodeString(data)
	if err != nil {
		return "" // or handle the error properly
	}
	decoded := make([]byte, len(raw))
	for i := range raw {
		decoded[i] = raw[i] ^ 0xAA
	}
	return string(decoded)
}
