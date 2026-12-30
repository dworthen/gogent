package util

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

func EncryptAES(plaintext, hexKey string) (string, error) {

	text := []byte(plaintext)
	keyBytes, err := hex.DecodeString(hexKey)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(keyBytes)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, gcm.NonceSize())
	rand.Read(nonce)

	ciphertext := gcm.Seal(nonce, nonce, text, nil)
	return hex.EncodeToString(ciphertext), nil
}

func DecryptAES(ciphertextHex, hexKey string) (string, error) {
	ciphertext, err := hex.DecodeString(ciphertextHex)
	if err != nil {
		return "", err
	}

	keyBytes, err := hex.DecodeString(hexKey)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(keyBytes)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return "", fmt.Errorf("ciphertext too short")
	}

	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}

type GenerateAESKeyFromPasscodeOptions struct {
	iterations int
	keySize    int
}

func newGenerateAESKeyFromPasscodeOptions(opts ...func(*GenerateAESKeyFromPasscodeOptions)) *GenerateAESKeyFromPasscodeOptions {
	options := &GenerateAESKeyFromPasscodeOptions{
		iterations: 600_000, // OWASP recommendation for PBKDF2-SHA256
		keySize:    32,      // AES-256 key size in bytes
	}
	for _, opt := range opts {
		opt(options)
	}
	return options
}

func GenerateAESKeyFromPasscode(passcode string, salt string, opts ...func(*GenerateAESKeyFromPasscodeOptions)) (string, error) {
	saltBytes, err := hex.DecodeString(salt)
	if err != nil {
		return "", err
	}

	options := newGenerateAESKeyFromPasscodeOptions(opts...)

	key, err := pbkdf2.Key(sha256.New, passcode, saltBytes, options.iterations, options.keySize)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(key), nil
}
