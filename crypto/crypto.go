package crypto

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
)

type Cryptor struct {
	block cipher.Block
}

func NewCryptor(key []byte) (*Cryptor, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("failed to create AES cipher: %w", err)
	}
	return &Cryptor{block: block}, nil
}

func (c *Cryptor) Encrypt(plaintext []byte) (string, error) {
	paddedPlaintext, err := pkcs7Pad(plaintext, aes.BlockSize)
	if err != nil {
		return "", fmt.Errorf("failed to pad plaintext: %w", err)
	}
	ciphertext := make([]byte, aes.BlockSize+len(paddedPlaintext))
	iv := ciphertext[:aes.BlockSize]
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return "", fmt.Errorf("failed to generate IV: %w", err)
	}
	mode := cipher.NewCBCEncrypter(c.block, iv)
	mode.CryptBlocks(ciphertext[aes.BlockSize:], paddedPlaintext)
	return base64.URLEncoding.EncodeToString(ciphertext), nil
}

func (c *Cryptor) Decrypt(ciphertext string) (string, error) {
	ciphertextBytes, err := base64.URLEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", fmt.Errorf("failed to decode base64 ciphertext: %w", err)
	}
	if len(ciphertextBytes) < aes.BlockSize {
		return "", fmt.Errorf("invalid ciphertext length")
	}
	iv := ciphertextBytes[:aes.BlockSize]
	ciphertextBytes = ciphertextBytes[aes.BlockSize:]
	mode := cipher.NewCBCDecrypter(c.block, iv)
	mode.CryptBlocks(ciphertextBytes, ciphertextBytes)
	plaintext, err := pkcs7UnPad(ciphertextBytes)
	if err != nil {
		return "", fmt.Errorf("failed to unpad plaintext: %w", err)
	}
	return string(plaintext), nil
}

// pkcs7Pad pads the given data using PKCS#7 padding.
func pkcs7Pad(data []byte, blockSize int) ([]byte, error) {
	padding := blockSize - (len(data) % blockSize)
	padtext := bytes.Repeat([]byte{byte(padding)}, padding)
	return append(data, padtext...), nil
}

// pkcs7UnPad unpads the given data using PKCS#7 padding.
func pkcs7UnPad(data []byte) ([]byte, error) {
	length := len(data)
	unpadding := int(data[length-1])
	if unpadding > length {
		return nil, fmt.Errorf("invalid PKCS#7 padding")
	}
	return data[:(length - unpadding)], nil
}
