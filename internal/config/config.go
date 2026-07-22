package config

import (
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

// Config represents the full application configuration.
type Config struct {
	Environment string      `mapstructure:"environment"`
	LogLevel    string      `mapstructure:"log_level"`
	AI          AIConfig    `mapstructure:"ai"`
	Agent       AgentConfig `mapstructure:"agent"`
}

// LoadConfig reads configuration from the specified YAML file.
func LoadConfig(path string) (*Config, error) {
	viper.SetConfigFile(path)
	viper.SetConfigType("yaml")

	// Defaults
	viper.SetDefault("environment", "development")
	viper.SetDefault("log_level", "info")
	viper.SetDefault("ai.provider", "groq")
	viper.SetDefault("ai.model", "llama-3.3-70b-versatile")
	viper.SetDefault("agent.max_iterations", 25)
	viper.SetDefault("agent.command_timeout", 30)

	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
