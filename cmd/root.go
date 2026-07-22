package cmd

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"nova/internal/agent"
	"nova/internal/config"
	"nova/internal/llm/groq"
	"nova/internal/logger"
	"nova/internal/tools"
	"nova/internal/tools/bash"
	"nova/internal/tools/filesystem"
	toolsgit "nova/internal/tools/git"
	toolsgh "nova/internal/tools/github"
	"nova/internal/tools/search"
)

var rootCmd = &cobra.Command{
	Use:   "nova",
	Short: "Nova — AI-powered autonomous developer agent",
	Long:  `Nova is an AI agent that reasons, executes tools, and iterates until your task is complete.`,
	Run: func(cmd *cobra.Command, args []string) {
		log := logger.NewLogger()

		// Load configuration
		cfg, err := config.LoadConfig("configs/config.yaml")
		if err != nil {
			log.Error("Could not load configuration: %v", err)
			log.Info("Using defaults: groq/llama-3.3-70b-versatile, 25 iterations, 30s timeout")
			cfg = &config.Config{
				AI:    config.AIConfig{Provider: "groq", Model: "llama-3.3-70b-versatile"},
				Agent: config.AgentConfig{MaxIterations: 25, CommandTimeout: 30},
			}
		}

		// Initialize LLM provider
		provider, err := groq.New(cfg.AI.Model)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			fmt.Fprintln(os.Stderr, "Make sure GROQ_API_KEY is set in your .env file or environment.")
			os.Exit(1)
		}

		// Build tool registry
		registry := tools.NewRegistry()
		timeout := time.Duration(cfg.Agent.CommandTimeout) * time.Second

		cwd, _ := os.Getwd()
		registry.Register(bash.New(cwd, timeout))
		registry.Register(filesystem.NewReadFile())
		registry.Register(filesystem.NewWriteFile())
		registry.Register(filesystem.NewListDirectory())
		registry.Register(toolsgit.NewStatus())
		registry.Register(toolsgit.NewDiff())
		registry.Register(toolsgit.NewAdd())
		registry.Register(toolsgit.NewCommit())
		registry.Register(toolsgit.NewLog())
		registry.Register(toolsgh.New())
		registry.Register(search.New())

		// Create agent
		nova := agent.New(provider, registry, cfg.Agent.MaxIterations)

		// Route to one-shot or REPL
		if len(args) > 0 {
			input := strings.Join(args, " ")
			runOneShot(nova, input)
		} else {
			runREPL(nova)
		}
	},
}

// Execute runs the root command.
func Execute() error {
	return rootCmd.Execute()
}

// runOneShot processes a single input and exits.
func runOneShot(nova *agent.Agent, input string) {
	ctx := context.Background()
	answer, err := nova.Run(ctx, input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "\nError: %v\n", err)
		os.Exit(1)
	}
	if answer != "" {
		fmt.Printf("\n%s\n", answer)
	}
}

// runREPL starts the interactive agent loop.
func runREPL(nova *agent.Agent) {
	fmt.Println("🚀 Nova Agent Ready")
	fmt.Println("   Type your request, or 'exit' to quit.")
	fmt.Println()

	scanner := bufio.NewScanner(os.Stdin)
	// Increase scanner buffer for large inputs
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	for {
		fmt.Print("nova> ")
		if !scanner.Scan() {
			break
		}

		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}

		if strings.EqualFold(input, "exit") || strings.EqualFold(input, "quit") {
			fmt.Println("Goodbye!")
			break
		}

		if strings.EqualFold(input, "clear") {
			nova.ClearHistory()
			fmt.Println("Conversation cleared.")
			continue
		}

		ctx := context.Background()
		answer, err := nova.Run(ctx, input)
		if err != nil {
			fmt.Fprintf(os.Stderr, "\nError: %v\n\n", err)
			continue
		}
		if answer != "" {
			fmt.Printf("\n%s\n\n", answer)
		}
	}
}
