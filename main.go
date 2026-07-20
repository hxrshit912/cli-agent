package main

import (
	"nova/cmd"
	"nova/internal/logger"

	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables from .env file if it exists
	_ = godotenv.Load()

	// Initialize logger
	log := logger.NewLogger()
	log.Info("Starting Nova...")

	// Execute root command
	if err := cmd.Execute(); err != nil {
		log.Fatal("Failed to execute command: %v", err)
	}
}
