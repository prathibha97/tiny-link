package shortener

import (
	"crypto/rand"
	"encoding/base64"
)

func generateCode() (string, error) {
	bytes := make([]byte, 6)

	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(bytes), nil
}
