package util

import "testing"

func TestGenerateRandomHex(t *testing.T) {
	tests := []struct {
		byteLength     uint32
		expectedLength int
	}{
		{byteLength: 1, expectedLength: 2},
		{byteLength: 2, expectedLength: 4},
		{byteLength: 4, expectedLength: 8},
	}
	for _, tt := range tests {
		result := GenerateRandomHex(tt.byteLength)
		if len(result) != tt.expectedLength {
			t.Errorf("GenerateRandomHex(%d) = %s; want length %d", tt.byteLength, result, tt.expectedLength)
		}
	}
}

func TestGenerateNumericPassCode(t *testing.T) {
	tests := []struct {
		length         uint32
		expectedLength int
	}{
		{length: 1, expectedLength: 1},
		{length: 2, expectedLength: 2},
		{length: 4, expectedLength: 4},
		{length: 6, expectedLength: 6},
	}
	for _, tt := range tests {
		result := GenerateNumericPassCode(tt.length)
		if len(result) != tt.expectedLength {
			t.Errorf("GenerateNumericPassCode(%d) = %s; want length %d", tt.length, result, tt.expectedLength)
		}
	}
}
