package util

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"unicode"
)

func LoadConfig[T any](filePath string, config *T, required bool) error {
	filePath, err := ResolvePath(filePath)
	if err != nil {
		return err
	}

	ext := path.Ext(filePath)
	if ext != ".json" {
		return fmt.Errorf("unsupported config file extension: %s - only .json is supported", ext)
	}

	if exists, err := PathExists(filePath); err != nil {
		return err
	} else if !exists {
		if required {
			return fmt.Errorf("required config file does not exist: %s", filePath)
		}
		return nil
	}

	fileBytes, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}

	err = json.Unmarshal(fileBytes, config)
	if err != nil {
		return err
	}

	return nil
}

func SaveConfig[T any](filePath string, config T) error {
	filePath, err := ResolvePath(filePath)
	if err != nil {
		return err
	}

	ext := path.Ext(filePath)
	if ext != ".json" {
		return fmt.Errorf("unsupported config file extension: %s - only .json is supported", ext)
	}

	dir := path.Dir(filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	fileBytes, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}

	err = WriteAtomic(filePath, fileBytes, 0644)
	if err != nil {
		return err
	}

	return nil
}

func toCamelCase(input string) string {
	if input == "" {
		return ""
	}

	output := ""
	capNext := false
	for _, r := range input {
		if r == '_' || r == '-' || r == ' ' {
			capNext = true
			continue
		}
		if capNext {
			output += string(unicode.ToUpper(r))
			capNext = false
		} else {
			output += string(unicode.ToLower(r))
		}
	}
	return output
}

func LoadEnvConfig[T any](config *T, envNames ...string) error {
	values := make(map[string]string)

	for _, envName := range envNames {
		if value, exists := os.LookupEnv(envName); exists {
			values[toCamelCase(envName)] = value
		}
	}

	configBytes, err := json.Marshal(values)
	if err != nil {
		return err
	}
	err = json.Unmarshal(configBytes, config)
	if err != nil {
		return err
	}

	return nil
}
