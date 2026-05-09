package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// AgentConfig holds all configuration for the LocalAgent binary.
type AgentConfig struct {
	SaaSURL  string         `yaml:"saas_url"`
	Email    string         `yaml:"email"`
	Password string         `yaml:"password"`
	Exchange ExchangeConfig `yaml:"exchange"`
}

// ExchangeConfig holds Binance API credentials.
// These values NEVER leave the local machine.
type ExchangeConfig struct {
	Name      string `yaml:"name"` // binance
	APIKey    string `yaml:"api_key"`
	SecretKey string `yaml:"secret_key"`
	Sandbox   bool   `yaml:"sandbox"`
}

// Load reads agent config from a YAML file.
func Load(path string) (*AgentConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read agent config: %w", err)
	}

	var cfg AgentConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse agent config: %w", err)
	}

	if cfg.SaaSURL == "" {
		return nil, fmt.Errorf("saas_url is required")
	}
	if cfg.Exchange.APIKey == "" || cfg.Exchange.SecretKey == "" {
		return nil, fmt.Errorf("exchange api_key and secret_key are required")
	}

	return &cfg, nil
}
