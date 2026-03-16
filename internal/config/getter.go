package config

import (
	"fmt"
	"os"
)

func getEnv(name string) (string, error) {

	value, exists := os.LookupEnv(name)

	if !exists {
		return "", fmt.Errorf("variable key: %s not provided", name)
	}

	if value == "" {
		return "", fmt.Errorf("variable key: %s is empty", name)
	}

	return value, nil
}
