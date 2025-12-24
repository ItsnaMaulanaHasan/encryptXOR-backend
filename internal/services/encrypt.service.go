package services

import (
	"errors"
	"strconv"
	"strings"
)

type EncryptService struct{}

func NewEncryptService() *EncryptService {
	return &EncryptService{}
}

func (s *EncryptService) Encrypt(plainText string, key string) (string, error) {
	if plainText == "" {
		return "", errors.New("plaintext cannot be empty")
	}

	if key == "" {
		return "", errors.New("key cannot be empty")
	}

	plainByte := []byte(plainText)
	keyByte := []byte(key)

	var cipher []string
	for i := 0; i < len(plainByte); i++ {
		val := plainByte[i] ^ keyByte[i%len(keyByte)]
		cipher = append(cipher, strconv.Itoa(int(val)))
	}

	return strings.Join(cipher, " "), nil
}
