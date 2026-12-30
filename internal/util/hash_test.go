package util

import "testing"

func TestHashAndVerifyPassword(t *testing.T) {
	password := "mysecretpassword"

	encodedHash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}

	match, err := VerifyPassword(password, encodedHash)
	if err != nil {
		t.Fatalf("VerifyPassword failed: %v", err)
	}
	if !match {
		t.Fatalf("VerifyPassword returned false, expected true")
	}
}

func TestHashAndVerifyPasswordWithOptions(t *testing.T) {
	password := "mysecretpassword"

	encodedHash, err := HashPassword(password, HashPasswordWithMemoryCost(128*1024), HashPasswordWithIterations(4), HashPasswordWithParallelism(4))
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}

	match, err := VerifyPassword(password, encodedHash)
	if err != nil {
		t.Fatalf("VerifyPassword failed: %v", err)
	}
	if !match {
		t.Fatalf("VerifyPassword returned false, expected true")
	}
}
func TestVerifyPasswordWithInvalidHash(t *testing.T) {
	invalidHash := "invalid$hash"

	match, err := VerifyPassword("password", invalidHash)
	if err == nil {
		t.Fatalf("VerifyPassword did not return an error for invalid hash")
	}
	if match {
		t.Fatalf("VerifyPassword returned true for invalid hash, expected false")
	}
}
