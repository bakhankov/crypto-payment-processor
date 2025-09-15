package crypto

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

func CheckSignature(signature, key string, data []byte) (bool, error) {
	if key == "" {
		return false, fmt.Errorf("shared key is empty")
	}

	hash := hmac.New(sha256.New, []byte(key))
	_, err := hash.Write(data)
	if err != nil {
		return false, fmt.Errorf("can't create signature: %w", err)
	}

	expected := hex.EncodeToString(hash.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(signature)), nil
}

func CreateSignature(key string, data []byte) (string, error) {
	if key == "" {
		return "", fmt.Errorf("shared key is empty")
	}

	hash := hmac.New(sha256.New, []byte(key))
	_, err := hash.Write(data)
	if err != nil {
		return "", fmt.Errorf("can't create signature: %w", err)
	}

	return hex.EncodeToString(hash.Sum(nil)), nil
}
