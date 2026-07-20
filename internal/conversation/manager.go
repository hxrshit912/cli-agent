package conversation

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"nova/internal/ai"
	aimodels "nova/internal/ai/models"
	sysctx "nova/internal/context"
	"nova/internal/logger"
	"nova/internal/models"
)

type Message struct {
	Role    string    `json:"role"`
	Content string    `json:"content"`
	Time    time.Time `json:"time"`
}

type PendingAction struct {
	Intent     string            `json:"intent"`
	Parameters map[string]string `json:"parameters"`
	Missing    []string          `json:"missing"`
}

type ConversationState struct {
	PendingAction PendingAction        `json:"pending_action"`
	SystemContext sysctx.EngineContext `json:"system_context"`
}

type Manager struct {
	aiProvider ai.AIProvider
	registry   *models.ActionRegistry
	state      ConversationState
	history    []Message
	log        *logger.Logger
	ctxEngine  *sysctx.Engine
}

func NewManager(aiProvider ai.AIProvider, registry *models.ActionRegistry) *Manager {
	return &Manager{
		aiProvider: aiProvider,
		registry:   registry,
		state: ConversationState{
			PendingAction: PendingAction{
				Parameters: make(map[string]string),
				Missing:    make([]string, 0),
			},
		},
		history:   make([]Message, 0),
		log:       logger.NewLogger(),
		ctxEngine: sysctx.NewEngine(),
	}
}

func (m *Manager) addMessage(role, content string) {
	m.history = append(m.history, Message{Role: role, Content: content, Time: time.Now()})
	if len(m.history) > 10 {
		m.history = m.history[len(m.history)-10:]
	}
}

// ProcessMessage sends input to the AI and returns the conversational response + any ready actions.
func (m *Manager) ProcessMessage(ctx context.Context, input string) (string, []*models.ActionRequest) {
	m.addMessage("user", input)
	m.state.SystemContext = m.ctxEngine.BuildContext()

	stateBytes, _ := json.MarshalIndent(m.state, "", "  ")
	historyBytes, _ := json.MarshalIndent(m.history, "", "  ")
	m.log.Debug("State:\n%s", string(stateBytes))

	update, err := m.aiProvider.UpdateState(ctx, string(stateBytes), string(historyBytes), input)
	if err != nil {
		return fmt.Sprintf("AI Error: %v", err), nil
	}

	updateBytes, _ := json.MarshalIndent(update, "", "  ")
	m.log.Debug("AI response:\n%s", string(updateBytes))

	m.addMessage("assistant", update.Response)

	// Process any actions the AI attached
	reqs, missingPrompts := m.processActions(update.Actions)

	finalResponse := update.Response
	for _, mp := range missingPrompts {
		if finalResponse != "" {
			finalResponse += "\n\n"
		}
		finalResponse += mp
	}

	// Update the history with the actual final response shown to the user
	if len(m.history) > 0 && m.history[len(m.history)-1].Role == "assistant" {
		m.history[len(m.history)-1].Content = finalResponse
	}

	return finalResponse, reqs
}

// processActions merges AI-extracted actions into state and returns any that are ready to execute.
func (m *Manager) processActions(actions []aimodels.ActionUpdate) ([]*models.ActionRequest, []string) {
	if len(actions) == 0 {
		return nil, nil
	}

	var ready []*models.ActionRequest
	var missingPrompts []string

	for _, action := range actions {
		// Handle Cancel
		if action.Intent == string(models.ActionTypeCancel) {
			m.clearState()
			continue
		}
		// Handle Exit
		if action.Intent == string(models.ActionTypeExit) {
			os.Exit(0)
		}

		// New intent → reset pending state for it
		if action.Intent != "" && action.Intent != m.state.PendingAction.Intent {
			m.state.PendingAction = PendingAction{
				Intent:     action.Intent,
				Parameters: make(map[string]string),
				Missing:    make([]string, 0),
			}
		}

		// Merge parameters (skip empty strings)
		if m.state.PendingAction.Parameters == nil {
			m.state.PendingAction.Parameters = make(map[string]string)
		}
		for k, v := range action.Parameters {
			if v != "" {
				m.state.PendingAction.Parameters[k] = v
			}
		}

		// Look up in registry
		if m.state.PendingAction.Intent == "" {
			continue
		}
		regAction, exists := m.registry.Get(models.ActionType(m.state.PendingAction.Intent))
		if !exists {
			m.log.Debug("Unknown intent: %s — skipping", m.state.PendingAction.Intent)
			m.state.PendingAction = PendingAction{Parameters: make(map[string]string), Missing: make([]string, 0)}
			continue
		}

		// Check what's missing
		m.state.PendingAction.Missing = make([]string, 0)
		for _, req := range regAction.RequiredArgs {
			if val := m.state.PendingAction.Parameters[req]; val == "" {
				m.state.PendingAction.Missing = append(m.state.PendingAction.Missing, req)
			}
		}

		if len(m.state.PendingAction.Missing) == 0 {
			// Ready to execute
			ready = append(ready, &models.ActionRequest{
				Action: regAction,
				Args:   m.state.PendingAction.Parameters,
			})
			m.log.Debug("Action ready: %s %v", m.state.PendingAction.Intent, m.state.PendingAction.Parameters)
			m.state.PendingAction = PendingAction{Parameters: make(map[string]string), Missing: make([]string, 0)}
		} else {
			// Missing params → ask for them explicitly
			firstMissing := m.state.PendingAction.Missing[0]
			promptText := regAction.Prompts[firstMissing]
			if promptText == "" {
				promptText = fmt.Sprintf("What should the %s be?", firstMissing)
			}
			missingPrompts = append(missingPrompts, promptText)
		}
	}

	return ready, missingPrompts
}

func (m *Manager) clearState() {
	m.state.PendingAction = PendingAction{Parameters: make(map[string]string), Missing: make([]string, 0)}
	m.history = nil
}
