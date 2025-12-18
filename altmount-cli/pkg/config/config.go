package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Config stores the configuration for the CLI
type Config struct {
	URL    string `json:"url"`
	APIKey string `json:"api_key"`
}

var getConfigFile = func() (string, error) {
	configDir, err := getConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(configDir, "config.json"), nil
}

// Save writes the configuration to the config file
func (c *Config) Save() error {
	configFile, err := getConfigFile()
	if err != nil {
		return err
	}

	configDir := filepath.Dir(configFile)
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(configFile, data, 0600)
}

// Load reads the configuration from the config file
func Load() (*Config, error) {
	configFile, err := getConfigFile()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(configFile)
	if err != nil {
		if os.IsNotExist(err) {
			return &Config{}, nil
		}
		return nil, err
	}

	var c Config
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, err
	}

	return &c, nil
}

func getConfigDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".altmount-cli"), nil
}
