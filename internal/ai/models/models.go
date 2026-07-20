package models

import "errors"

var (
	ErrQuotaExceeded = errors.New("ai quota exceeded")
	ErrNetwork       = errors.New("ai network error")
)

// ActionUpdate represents one extracted command intent from the AI.
type ActionUpdate struct {
	Intent     string            `json:"intent,omitempty"`
	Parameters map[string]string `json:"parameters,omitempty"`
}

// StateUpdate is the unified AI response — always has a conversational reply,
// optionally with executable actions attached.
type StateUpdate struct {
	Response string         `json:"response"`           // Always present — natural language
	Actions  []ActionUpdate `json:"actions,omitempty"`   // Present when user triggers operations
}
