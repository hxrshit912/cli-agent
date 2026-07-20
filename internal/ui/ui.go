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

		ctx := context.Background()
		response, reqs := m.convMgr.ProcessMessage(ctx, input)

		if response != "" {
			fmt.Println(response)
		}

		// Execute all ready actions in order
		for _, req := range reqs {
			m.executeAction(scanner, req)
		}
	}
}

// executeAction validates and runs a single action request.
func (m *Manager) executeAction(scanner *bufio.Scanner, req *models.ActionRequest) {
	// Safety check for destructive actions
	needsConfirm, msg := m.validator.NeedsConfirmation(req.Action.Type, req.Args)
	if needsConfirm {
		fmt.Println(msg)
		fmt.Print("(Y/n)\n> ")
		if scanner.Scan() {
			confirmInput := strings.TrimSpace(strings.ToLower(scanner.Text()))
			if confirmInput == "n" || confirmInput == "no" {
				fmt.Println("Aborted.")
				return
			}
			// "y", "yes", or just pressing Enter all confirm
		} else {
			return
		}
	}

	fmt.Printf("Executing: %s\n", req.Action.Description)
	output, err := m.exec.Execute(req)
	if err != nil {
		fmt.Println("Error:", err)
	} else if output != "" {
		fmt.Println(output)
	}
}
