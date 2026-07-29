package config

import (
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

// AIConfig holds the AI provider configuration.
type AIConfig struct {
	Provider string `mapstructure:"provider"`
	Model    string `mapstructure:"model"`
}

// AgentConfig holds agent-specific settings.
type AgentConfig struct {
	MaxIterations  int `mapstructure:"max_iterations"`
	CommandTimeout int `mapstructure:"command_timeout"` // seconds
}

type Config struct {
	Environment string       `mapstructure:"environment"`
	LogLevel    string       `mapstructure:"log_level"`
	AI          AIConfig     `mapstructure:"ai"`
	Agent       AgentConfig  `mapstructure:"agent"`
	Github      GithubConfig `mapstructure:"github"`
}

// GithubConfig holds the GitHub bot configuration.
type GithubConfig struct {
	WebhookSecret string `mapstructure:"webhook_secret"`
	WebhookPort   int    `mapstructure:"webhook_port"`
}

// LoadConfig reads configuration from standard locations.
func LoadConfig() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("configs/")
	viper.AddConfigPath(".")

	if home, err := os.UserHomeDir(); err == nil {
		viper.AddConfigPath(filepath.Join(home, ".config", "nova"))
		viper.AddConfigPath(filepath.Join(home, ".nova"))
	}

	// Defaults
	viper.SetDefault("environment", "development")
	viper.SetDefault("log_level", "info")
	viper.SetDefault("ai.provider", "groq")
	viper.SetDefault("ai.model", "llama-3.3-70b-versatile")
	viper.SetDefault("agent.max_iterations", 25)
	viper.SetDefault("agent.command_timeout", 30)
	viper.SetDefault("github.webhook_port", 8080)

	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
