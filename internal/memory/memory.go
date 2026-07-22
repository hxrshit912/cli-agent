package memory

import (
	"nova/internal/llm"
)

// Store manages the complete conversation history for the agent.
// Unlike the old conversation manager, it never discards messages —
// the full context is preserved for the duration of a session.
type Store struct {
	messages []llm.Message
}

// New creates a new empty memory store.
func New() *Store {
	return &Store{
		messages: make([]llm.Message, 0),
	}
}

// AddSystemPrompt sets the system prompt as the first message.
// Should only be called once at initialization.
func (s *Store) AddSystemPrompt(content string) {
	s.messages = append(s.messages, llm.Message{
		Role:    llm.RoleSystem,
		Content: content,
	})
}

// AddUserMessage appends a user message to the history.
func (s *Store) AddUserMessage(content string) {
	s.messages = append(s.messages, llm.Message{
		Role:    llm.RoleUser,
		Content: content,
	})
}

// AddAssistantMessage appends an assistant message (with optional tool calls) to the history.
func (s *Store) AddAssistantMessage(msg *llm.Message) {
	s.messages = append(s.messages, *msg)
}

// AddToolResult appends a tool result message to the history.
func (s *Store) AddToolResult(toolCallID, toolName, result string) {
	s.messages = append(s.messages, llm.Message{
		Role:       llm.RoleTool,
		Content:    result,
		ToolCallID: toolCallID,
		ToolName:   toolName,
	})
}

// Messages returns the full conversation history.
func (s *Store) Messages() []llm.Message {
	return s.messages
}

// Len returns the number of messages in the store.
func (s *Store) Len() int {
	return len(s.messages)
}

// Clear resets the conversation history, preserving the system prompt if present.
func (s *Store) Clear() {
	if len(s.messages) > 0 && s.messages[0].Role == llm.RoleSystem {
		systemMsg := s.messages[0]
		s.messages = []llm.Message{systemMsg}
	} else {
		s.messages = make([]llm.Message, 0)
	}
}
