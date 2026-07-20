package groq

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	aimodels "nova/internal/ai/models"
	"nova/internal/ai/prompt"
	"nova/internal/logger"
	"nova/internal/models"
)

type Provider struct {
	model    string
	apiKey   string
	registry *models.ActionRegistry
	client   *http.Client
	log      *logger.Logger
}

// NewProvider initializes the Groq provider.
func NewProvider(modelName string, registry *models.ActionRegistry) (*Provider, error) {
	apiKey := os.Getenv("GROQ_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("invalid or missing GROQ_API_KEY environment variable")
	}

	if modelName == "" {
		modelName = "llama-3.1-8b-instant"
	}

	return &Provider{
		model:    modelName,
		apiKey:   apiKey,
		registry: registry,
		client:   &http.Client{Timeout: 15 * time.Second},
		log:      logger.NewLogger(),
	}, nil
}

type groqMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type groqResponseFormat struct {
	Type string `json:"type"`
}

type groqRequest struct {
	Model          string              `json:"model"`
	Messages       []groqMessage       `json:"messages"`
	Temperature    float32             `json:"temperature"`
	ResponseFormat *groqResponseFormat `json:"response_format,omitempty"`
}

type groqResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

func (p *Provider) UpdateState(ctx context.Context, state string, history string, request string) (*aimodels.StateUpdate, error) {
	promptBuilder := prompt.NewBuilder().AddRegistry(p.registry)
	systemPrompt := promptBuilder.Build()

	stateContext := fmt.Sprintf("Current Conversation State:\n%s\n\nConversation History:\n%s", state, history)

	reqBody := groqRequest{
		Model: p.model,
		Messages: []groqMessage{
			{Role: "system", Content: systemPrompt + "\n\n" + stateContext},
			{Role: "user", Content: request},
		},
		Temperature: 0.0,
		ResponseFormat: &groqResponseFormat{
			Type: "json_object",
		},
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal groq request: %w", err)
	}

	p.log.Debug("Endpoint: https://api.groq.com/openai/v1/chat/completions")
	p.log.Debug("Model: %s", p.model)
	p.log.Debug("Request Payload: %s", string(jsonData))

	maxRetries := 3
	for attempt := 0; attempt < maxRetries; attempt++ {
		httpReq, err := http.NewRequestWithContext(ctx, "POST", "https://api.groq.com/openai/v1/chat/completions", bytes.NewBuffer(jsonData))
		if err != nil {
			return nil, err
		}

		httpReq.Header.Set("Authorization", "Bearer "+p.apiKey)
		httpReq.Header.Set("Content-Type", "application/json")

		resp, err := p.client.Do(httpReq)
		if err != nil {
			if attempt == maxRetries-1 {
				return nil, fmt.Errorf("network failure contacting groq API: %w", err)
			}
			time.Sleep(time.Duration(1<<attempt) * time.Second)
			continue
		}

		if resp.StatusCode == 429 {
			resp.Body.Close()
			if attempt == maxRetries-1 {
				return nil, aimodels.ErrQuotaExceeded
			}
			time.Sleep(time.Duration(1<<attempt) * time.Second)
			continue
		}

		p.log.Debug("Response Status: %d", resp.StatusCode)
		if resp.StatusCode != 200 {
			bodyBytes, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			p.log.Debug("Response Body: %s", string(bodyBytes))
			return nil, fmt.Errorf("Groq API Error (%d): %s", resp.StatusCode, string(bodyBytes))
		}

		var apiResp groqResponse
		if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
			resp.Body.Close()
			return nil, fmt.Errorf("failed to decode groq response: %w", err)
		}
		resp.Body.Close()

		if len(apiResp.Choices) == 0 {
			return nil, fmt.Errorf("groq returned an empty response")
		}

		content := apiResp.Choices[0].Message.Content

		// Clean up potential markdown formatting
		content = strings.TrimSpace(content)
		content = strings.TrimPrefix(content, "```json")
		content = strings.TrimPrefix(content, "```")
		content = strings.TrimSuffix(content, "```")
		content = strings.TrimSpace(content)

		var nluResp aimodels.StateUpdate
		if err := json.Unmarshal([]byte(content), &nluResp); err != nil {
			return nil, fmt.Errorf("failed to parse AI response as JSON: %w\nResponse was: %s", err, content)
		}

		return &nluResp, nil
	}

	return nil, fmt.Errorf("groq api failed after %d retries", maxRetries)
}
