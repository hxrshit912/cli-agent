package config

import (
	"github.com/spf13/viper"
	"nova/internal/models"
)

// LoadConfig reads the configuration from the specified YAML file
func LoadConfig(path string) (*models.Config, error) {
	viper.SetConfigFile(path)
	viper.SetConfigType("yaml")
	
	// Default configuration values
	viper.SetDefault("environment", "development")

	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}

	var cfg models.Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
