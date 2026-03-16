package config

import (
	"fmt"

	"github.com/joho/godotenv"
)

type Config struct {
	AiAPIKey string
}

func NewConfig(path string) (*Config, error) {

	err := godotenv.Load(path)

	if err != nil {
		return nil, fmt.Errorf("failed to load environment variables from path: %s: %w", path, err)
	}

	aiApiKey, err := getEnv("AI_API_KEY")

	if err != nil {
		return nil, fmt.Errorf("failed to get AI_API_KEY: %w", err)
	}

	cfg := &Config{
		AiAPIKey: aiApiKey,
	}

	return cfg, nil
}
