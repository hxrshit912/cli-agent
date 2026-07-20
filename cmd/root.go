package cmd

import (
	"os"

	"github.com/spf13/cobra"
	"nova/internal/config"
	"nova/internal/logger"
	"nova/internal/ui"
)

var rootCmd = &cobra.Command{
	Use:   "nova",
	Short: "Nova is an AI-powered developer terminal",
	Long:  `Nova helps you manage your Git and GitHub workflows directly from the terminal using AI.`,
	Run: func(cmd *cobra.Command, args []string) {
		uiManager := ui.NewManager()
		uiManager.StartShell()
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	cobra.OnInitialize(initConfig)
}

func initConfig() {
	log := logger.NewLogger()
	// Load configuration
	cfg, err := config.LoadConfig("configs/config.yaml")
	if err != nil {
		log.Error("Could not load configuration: %v", err)
		os.Exit(1)
	}
	log.Info("Configuration loaded successfully. Environment: %s", cfg.Environment)
}
