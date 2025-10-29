package ai

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

type GeminiClient struct {
	model *genai.GenerativeModel
}

func NewGeminiCient(apiKey string, modelName string) (*GeminiClient, error) {
	ctx := context.Background()

	httpClient := &http.Client{
		Timeout: 30 * time.Second,
	}
	// --- END ADD ---

	// Pass the custom client to the genai.NewClient
	client, err := genai.NewClient(ctx,
		option.WithAPIKey(apiKey),
		option.WithHTTPClient(httpClient), // <-- ADD THIS OPTION
	)

	if err != nil {
		return nil, fmt.Errorf("failed to create Gemini client: %w", err)
	}

	model := client.GenerativeModel(modelName)
	return &GeminiClient{model: model}, nil
}

func (c *GeminiClient) Generate(prompt string) (string, error) {
	ctx := context.Background()

	resp, err := c.model.GenerateContent(ctx, genai.Text(prompt))

	if err != nil {
		return "", fmt.Errorf("gemini generation error %w", err)
	}

	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		return "", fmt.Errorf("no content generated")
	}

	var generatedText string
	for _, part := range resp.Candidates[0].Content.Parts {
		if txt, ok := part.(genai.Text); ok {
			generatedText += string(txt)
		}
	}

	return generatedText, nil
}
