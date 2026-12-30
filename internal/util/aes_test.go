package util

import "testing"

func TestEncryptDecryptAES(t *testing.T) {
	plaintext := "Hello, World!"
	hexKey := GenerateRandomHex(16)

	ciphertext, err := EncryptAES(plaintext, hexKey)
	if err != nil {
		t.Fatalf("EncryptAES failed: %v", err)
	}

	decrypted, err := DecryptAES(ciphertext, hexKey)
	if err != nil {
		t.Fatalf("DecryptAES failed: %v", err)
	}

	if decrypted != plaintext {
		t.Fatalf("Decrypted text does not match original. Got %s, want %s", decrypted, plaintext)
	}
}

func TestGenerateAESKeyFromPasscode(t *testing.T) {
	passcode := "mysecretpasscode"
	salt := GenerateRandomHex(16)

	key, err := GenerateAESKeyFromPasscode(passcode, salt)
	if err != nil {
		t.Fatalf("GenerateAESKeyFromPasscode failed: %v", err)
	}
	if len(key) != 32*2 { // hex encoding doubles the length
		t.Fatalf("Generated key has incorrect length. Got %d, want %d", len(key), 32*2)
	}
}
