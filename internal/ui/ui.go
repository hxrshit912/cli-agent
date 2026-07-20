package ui

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"nova/internal/ai/groq"
	"nova/internal/conversation"
	"nova/internal/executor"
	"nova/internal/models"
	"nova/internal/validator"
)

// Manager handles the terminal user interface, text rendering, and colors.
type Manager struct {
	registry  *models.ActionRegistry
	convMgr   *conversation.Manager
	exec      *executor.Executor
	validator *validator.Validator
}

func NewManager() *Manager {
	registry := models.NewActionRegistry()

	// Initialize the AI Provider using Groq, passing the registry for dynamic prompt injection
	aiProvider, err := groq.NewProvider("llama-3.1-8b-instant", registry)
	if err != nil {
		fmt.Printf("Warning: Could not initialize AI Provider: %v\n", err)
	}

	return &Manager{
		registry:  registry,
		convMgr:   conversation.NewManager(aiProvider, registry),
		exec:      executor.NewExecutor(),
		validator: validator.NewValidator(registry),
	}
}

// ExecuteOneShot processes a single input string and exits.
func (m *Manager) ExecuteOneShot(input string) {
	scanner := bufio.NewScanner(os.Stdin)
	m.handleInput(input, scanner)
}

// StartShell begins the interactive REPL for Nova.
func (m *Manager) StartShell() {
	fmt.Println("🚀 Nova AI Terminal Ready")
	fmt.Println()

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			break
		}

		input := strings.TrimSpace(scanner.Text())

		if input == "" {
			continue
		}

		m.handleInput(input, scanner)
	}
}

// handleInput passes the user input to the conversation manager and executes resulting actions.
func (m *Manager) handleInput(input string, scanner *bufio.Scanner) {
	ctx := context.Background()
	response, reqs := m.convMgr.ProcessMessage(ctx, input)

	// If no actions are ready to execute (e.g. normal conversation or asking for missing args), print the AI's response.
	// We do NOT print raw LLM responses when an action is being executed.
	if len(reqs) == 0 && response != "" {
		fmt.Println(response)
	}

	// Execute all ready actions in order
	for _, req := range reqs {
		summary := m.executeAction(scanner, req)
		if summary != "" {
			fmt.Println(summary)
		}
	}
}

// executeAction validates and runs a single action request and returns a formatted CLI summary.
func (m *Manager) executeAction(scanner *bufio.Scanner, req *models.ActionRequest) string {
	// Safety check for destructive actions
	needsConfirm, msg := m.validator.NeedsConfirmation(req.Action.Type, req.Args)
	if needsConfirm {
		fmt.Println(msg)
		fmt.Print("(Y/n)\n> ")
		if scanner.Scan() {
			confirmInput := strings.TrimSpace(strings.ToLower(scanner.Text()))
			if confirmInput == "n" || confirmInput == "no" {
				return "✗ Action aborted by user."
			}
			// "y", "yes", or just pressing Enter all confirm
		} else {
			return "✗ Action aborted by user."
		}
	}

	output, err := m.exec.Execute(req)
	if err != nil {
		return fmt.Sprintf("✗ Failed: %v", err)
	}

	// Format professional CLI output
	switch req.Action.Type {
	case models.ActionTypeCommit:
		return "✓ Commit successful."
	case models.ActionTypePush, models.ActionTypeForcePush:
		return "✓ Pushed to remote."
	case models.ActionTypePull:
		return "✓ Pulled latest changes."
	case models.ActionTypeAdd:
		return "✓ Files staged."
	case models.ActionTypeStatus, models.ActionTypeHistory, models.ActionTypeDiff, models.ActionTypeListBranches, models.ActionTypeStashList, models.ActionTypeRemoteShow:
		// Read-only commands: output their raw result
		return output
	default:
		// Generic success fallback using the action description
		return fmt.Sprintf("✓ %s.", req.Action.Description)
	}
}
