package ai

import (
	"fmt"

	"github.com/spf13/viper"
)

type AIClient interface {
	Generate(prompt string) (string, error)
}

func NewClient() (AIClient, error) {
	provider := viper.GetString("provider")

	switch provider {
	case "gemini":
		apiKey := viper.GetString("keys.gemini")
		if apiKey == "" {
			return nil, fmt.Errorf("gemini API key not found")
		}

		modelName := viper.GetString("models.gemini.default")
		if modelName == "" {
			return nil, fmt.Errorf("default model not found")
		}

		return NewGeminiCient(apiKey, modelName)

	default:
		return nil, fmt.Errorf("unsupported AI provider in config")
	}
}
