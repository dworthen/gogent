package util

import (
	"os"
	"testing"
)

func TestLoadEnvConfig(t *testing.T) {
	err := os.Setenv("TEST_ENV", "test_value")
	if err != nil {
		t.Fatalf("Failed to set environment variable: %v", err)
	}
	defer os.Unsetenv("TEST_ENV")

	type Config struct {
		TestEnv    string `json:"testEnv"`
		EmptyValue string `json:"emptyValue"`
	}
	var config Config
	err = LoadEnvConfig(&config, "TEST_ENV")
	if err != nil {
		t.Fatalf("LoadEnvConfig failed: %v", err)
	}
	if config.TestEnv != "test_value" {
		t.Errorf("expected TestEnv to be 'test_value', got '%s'", config.TestEnv)
	}
	if config.EmptyValue != "" {
		t.Errorf("expected EmptyValue to be '', got '%s'", config.EmptyValue)
	}
}
