package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"nova/internal/agent"
	"nova/internal/bot"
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

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the Nova GitHub webhook server",
	Long:  `Run Nova as a background server listening for GitHub webhooks.`,
	Run: func(cmd *cobra.Command, args []string) {
		log := logger.NewLogger()

		cfg, err := config.LoadConfig()
		if err != nil {
			log.Error("Could not load configuration: %v", err)
			os.Exit(1)
		}

		provider, err := groq.New(cfg.AI.Model)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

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

		novaAgent := agent.New(provider, registry, cfg.Agent.MaxIterations)

		token := os.Getenv("GITHUB_TOKEN")
		if token == "" {
			log.Error("GITHUB_TOKEN environment variable is not set")
			os.Exit(1)
		}

		// Use the webhook secret from config or fallback to env var
		webhookSecret := cfg.Github.WebhookSecret
		if webhookSecret == "" || webhookSecret == "your_webhook_secret_here" {
			webhookSecret = os.Getenv("GITHUB_WEBHOOK_SECRET")
		}

		botUsername := os.Getenv("GITHUB_BOT_USERNAME")
		if botUsername == "" {
			// fallback default
			botUsername = "nova-bot"
		}

		githubBot := bot.NewGitHubBot(token, webhookSecret, botUsername, novaAgent)

		port := cfg.Github.WebhookPort
		if port == 0 {
			port = 8080
		}

		if err := githubBot.Start(port); err != nil {
			log.Error("Server failed: %v", err)
			os.Exit(1)
		}
	},
}

func init() {
	rootCmd.AddCommand(serveCmd)
}
