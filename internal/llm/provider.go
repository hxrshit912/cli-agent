package llm

import (
	"context"

	"nova/internal/tools"
)

// Role represents the role of a message sender in a conversation.
type Role string

const (
	RoleSystem    Role = "system"
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
	RoleTool      Role = "tool"
)

// ToolCall represents a tool invocation requested by the assistant.
type ToolCall struct {
	ID        string         `json:"id"`
	Name      string         `json:"name"`
	Arguments map[string]any `json:"arguments"`
}

// Message represents a single message in the conversation history.
type Message struct {
	Role       Role       `json:"role"`
	Content    string     `json:"content,omitempty"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`   // Present when assistant requests tool execution
	ToolCallID string     `json:"tool_call_id,omitempty"` // Present when role == RoleTool (response to a tool call)
	ToolName   string     `json:"name,omitempty"`         // Tool name for tool result messages
}

// Provider is the interface that all LLM backends must implement.
type Provider interface {
	// Chat sends the conversation history and available tool definitions to the LLM
	// and returns the assistant's response message.
	Chat(ctx context.Context, messages []Message, tools []tools.ToolDefinition) (*Message, error)
}
