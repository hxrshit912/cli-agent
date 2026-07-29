package main

import (
	"fmt"
	"os"
	"path/filepath"

	"nova/cmd"

	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables from home directory configs or current dir
	if home, err := os.UserHomeDir(); err == nil {
		_ = godotenv.Load(filepath.Join(home, ".config", "nova", ".env"))
		_ = godotenv.Load(filepath.Join(home, ".nova", ".env"))
	}
	_ = godotenv.Load()

	// Execute root command
	if err := cmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
