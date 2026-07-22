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

	"nova/internal/llm"
	"nova/internal/logger"
	"nova/internal/tools"
)

const apiURL = "https://api.groq.com/openai/v1/chat/completions"

// Provider implements llm.Provider using the Groq API (OpenAI-compatible).
type Provider struct {
	model  string
	apiKey string
	client *http.Client
	log    *logger.Logger
}

// New creates a new Groq provider.
func New(model string) (*Provider, error) {
	apiKey := os.Getenv("GROQ_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("GROQ_API_KEY environment variable is not set")
	}

	if model == "" {
		model = "llama-3.3-70b-versatile"
	}

	return &Provider{
		model:  model,
		apiKey: apiKey,
		client: &http.Client{Timeout: 60 * time.Second},
		log:    logger.NewLogger(),
	}, nil
}

// --- Request types ---

type chatRequest struct {
	Model       string            `json:"model"`
	Messages    []requestMessage  `json:"messages"`
	Tools       []tools.ToolDefinition `json:"tools,omitempty"`
	ToolChoice  any               `json:"tool_choice,omitempty"`
	Temperature float32           `json:"temperature"`
}

type requestMessage struct {
	Role       string              `json:"role"`
	Content    string              `json:"content,omitempty"`
	ToolCalls  []requestToolCall   `json:"tool_calls,omitempty"`
	ToolCallID string              `json:"tool_call_id,omitempty"`
	Name       string              `json:"name,omitempty"`
}

type requestToolCall struct {
	ID       string                `json:"id"`
	Type     string                `json:"type"`
	Function requestToolCallFunc   `json:"function"`
}

type requestToolCallFunc struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"` // JSON-encoded string
}

// --- Response types ---

type chatResponse struct {
	Choices []chatChoice `json:"choices"`
	Error   *apiError    `json:"error,omitempty"`
}

type apiError struct {
	Message          string `json:"message"`
	Type             string `json:"type"`
	Code             string `json:"code,omitempty"`
	FailedGeneration string `json:"failed_generation,omitempty"`
}

type chatChoice struct {
	Message      responseMessage `json:"message"`
	FinishReason string          `json:"finish_reason"`
}

type responseMessage struct {
	Role      string              `json:"role"`
	Content   *string             `json:"content"`
	ToolCalls []responseToolCall  `json:"tool_calls,omitempty"`
}

type responseToolCall struct {
	ID       string                  `json:"id"`
	Type     string                  `json:"type"`
	Function responseToolCallFunc    `json:"function"`
}

type responseToolCallFunc struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// Chat implements llm.Provider.
func (p *Provider) Chat(ctx context.Context, messages []llm.Message, toolDefs []tools.ToolDefinition) (*llm.Message, error) {
	// Convert internal messages to request format
	reqMessages := make([]requestMessage, 0, len(messages))
	for _, msg := range messages {
		rm := requestMessage{
			Role:       string(msg.Role),
			Content:    msg.Content,
			ToolCallID: msg.ToolCallID,
			Name:       msg.ToolName,
		}

		// Convert tool calls for assistant messages
		if len(msg.ToolCalls) > 0 {
			rm.ToolCalls = make([]requestToolCall, 0, len(msg.ToolCalls))
			for _, tc := range msg.ToolCalls {
				argsBytes, _ := json.Marshal(tc.Arguments)
				rm.ToolCalls = append(rm.ToolCalls, requestToolCall{
					ID:   tc.ID,
					Type: "function",
					Function: requestToolCallFunc{
						Name:      tc.Name,
						Arguments: string(argsBytes),
					},
				})
			}
		}

		reqMessages = append(reqMessages, rm)
	}

	reqBody := chatRequest{
		Model:       p.model,
		Messages:    reqMessages,
		Temperature: 0.1,
	}

	// Only include tools if we have them
	if len(toolDefs) > 0 {
		reqBody.Tools = toolDefs
		reqBody.ToolChoice = "auto"
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	p.log.Debug("Groq request: model=%s messages=%d tools=%d", p.model, len(messages), len(toolDefs))

	// Retry loop
	maxRetries := 3
	for attempt := 0; attempt < maxRetries; attempt++ {
		httpReq, err := http.NewRequestWithContext(ctx, "POST", apiURL, bytes.NewBuffer(jsonData))
		if err != nil {
			return nil, fmt.Errorf("failed to create request: %w", err)
		}

		httpReq.Header.Set("Authorization", "Bearer "+p.apiKey)
		httpReq.Header.Set("Content-Type", "application/json")

		resp, err := p.client.Do(httpReq)
		if err != nil {
			if attempt == maxRetries-1 {
				return nil, fmt.Errorf("network error contacting Groq API: %w", err)
			}
			time.Sleep(time.Duration(1<<attempt) * time.Second)
			continue
		}

		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			return nil, fmt.Errorf("failed to read response body: %w", err)
		}

		// Rate limiting
		if resp.StatusCode == 429 {
			if attempt == maxRetries-1 {
				return nil, fmt.Errorf("groq API rate limited after %d retries", maxRetries)
			}
			p.log.Debug("Rate limited, retrying in %ds...", 1<<attempt)
			time.Sleep(time.Duration(1<<attempt) * time.Second)
			continue
		}

		if resp.StatusCode != 200 {
			var errResp struct {
				Error *apiError `json:"error"`
			}
			if err := json.Unmarshal(body, &errResp); err == nil && errResp.Error != nil {
				// Handle specific LLaMA 3 tool calling formatting errors on Groq
				if errResp.Error.Code == "tool_use_failed" && errResp.Error.FailedGeneration != "" {
					p.log.Debug("Attempting to recover from Groq tool_use_failed bug...")
					if parsedMsg, parseErr := parseFailedGeneration(errResp.Error.FailedGeneration); parseErr == nil {
						p.log.Debug("Successfully recovered tool call from failed_generation")
						return parsedMsg, nil
					} else {
						p.log.Debug("Failed to parse failed_generation: %v", parseErr)
					}
				}
				
				if strings.Contains(errResp.Error.Message, "tool call validation failed: attempted to call tool") {
					p.log.Debug("Attempting to recover from Groq tool validation bug...")
					if parsedMsg, parseErr := parseValidationFailedMessage(errResp.Error.Message); parseErr == nil {
						p.log.Debug("Successfully recovered tool call from validation error message")
						return parsedMsg, nil
					} else {
						p.log.Debug("Failed to parse validation error message: %v", parseErr)
					}
				}
			}
			return nil, fmt.Errorf("groq API error (%d): %s", resp.StatusCode, string(body))
		}

		var apiResp chatResponse
		if err := json.Unmarshal(body, &apiResp); err != nil {
			return nil, fmt.Errorf("failed to decode response: %w", err)
		}

		if apiResp.Error != nil {
			return nil, fmt.Errorf("groq API error: %s", apiResp.Error.Message)
		}

		if len(apiResp.Choices) == 0 {
			return nil, fmt.Errorf("groq returned empty response")
		}

		choice := apiResp.Choices[0]
		result := &llm.Message{
			Role: llm.RoleAssistant,
		}

		if choice.Message.Content != nil {
			result.Content = *choice.Message.Content
		}

		// Parse tool calls
		if len(choice.Message.ToolCalls) > 0 {
			result.ToolCalls = make([]llm.ToolCall, 0, len(choice.Message.ToolCalls))
			for _, tc := range choice.Message.ToolCalls {
				var args map[string]any
				if err := json.Unmarshal([]byte(tc.Function.Arguments), &args); err != nil {
					// If we can't parse args, pass the raw string as an error
					args = map[string]any{"_raw": tc.Function.Arguments, "_parse_error": err.Error()}
				}

				result.ToolCalls = append(result.ToolCalls, llm.ToolCall{
					ID:        tc.ID,
					Name:      tc.Function.Name,
					Arguments: args,
				})
			}
		}

		p.log.Debug("Groq response: finish_reason=%s tool_calls=%d content_len=%d",
			choice.FinishReason, len(result.ToolCalls), len(result.Content))

		return result, nil
	}

	return nil, fmt.Errorf("groq API failed after %d retries", maxRetries)
}

func parseFailedGeneration(fg string) (*llm.Message, error) {
	startIdx := strings.Index(fg, "<function=")
	if startIdx == -1 {
		return nil, fmt.Errorf("no function tag found")
	}
	
	endIdx := strings.LastIndex(fg, "</function>")
	if endIdx == -1 {
		return nil, fmt.Errorf("no closing function tag found")
	}
	
	inner := fg[startIdx+len("<function=") : endIdx]
	return extractToolCallFromMangledString(inner)
}

func parseValidationFailedMessage(msg string) (*llm.Message, error) {
	prefix := "attempted to call tool '"
	startIdx := strings.Index(msg, prefix)
	if startIdx == -1 {
		return nil, fmt.Errorf("could not find start of tool string")
	}
	startIdx += len(prefix)
	
	endIdx := strings.Index(msg[startIdx:], "'")
	if endIdx == -1 {
		return nil, fmt.Errorf("could not find end of tool string")
	}
	
	toolStr := msg[startIdx : startIdx+endIdx]
	return extractToolCallFromMangledString(toolStr)
}

func extractToolCallFromMangledString(mangled string) (*llm.Message, error) {
	braceIdx := strings.Index(mangled, "{")
	if braceIdx == -1 {
		return nil, fmt.Errorf("no JSON object found")
	}
	
	namePart := mangled[:braceIdx]
	name := strings.TrimRight(namePart, ">")
	name = strings.TrimSpace(name)
	
	jsonStr := mangled[braceIdx:]
	jsonStr = strings.TrimRight(strings.TrimSpace(jsonStr), "> \n\r\t")
	
	var args map[string]any
	if err := json.Unmarshal([]byte(jsonStr), &args); err != nil {
		return nil, fmt.Errorf("failed to parse JSON args: %w", err)
	}
	
	fakeID := fmt.Sprintf("call_recovered_%d", time.Now().UnixNano())
	
	return &llm.Message{
		Role: llm.RoleAssistant,
		ToolCalls: []llm.ToolCall{
			{
				ID:        fakeID,
				Name:      name,
				Arguments: args,
			},
		},
	}, nil
}
