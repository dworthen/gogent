package util

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"
)

func GenerateRandomBytes(byteLength uint32) []byte {
	b := make([]byte, byteLength)
	rand.Read(b)
	return b
}

func GenerateRandomHex(byteLength uint32) string {
	return hex.EncodeToString(GenerateRandomBytes(byteLength))
}

func GenerateNumericPassCode(length uint32) string {
	b := make([]string, int(length))
	for i := 0; i < int(length); i++ {
		num, _ := rand.Int(rand.Reader, big.NewInt(10))
		b[i] = fmt.Sprintf("%d", num.Int64())
	}
	return strings.Join(b, "")
}
