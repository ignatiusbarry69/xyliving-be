package types

import (
	"crypto/rand"
	"encoding/base64"
)

func GenerateRandomToken() (string, error) {
	b := make([]byte, 32)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}

	return base64.URLEncoding.EncodeToString(b), nil
}

func GenerateVerificationToken() (string, string, error) {
	raw, err := GenerateRandomToken()
	if err != nil {
		return "", "", err
	}
	hash := HashToken(raw)
	return raw, hash, nil
}
