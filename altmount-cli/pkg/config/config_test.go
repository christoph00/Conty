package config

import (
	"os"
	"testing"
)

func TestSaveAndLoad(t *testing.T) {
	// Create a temporary config file
	tmpfile, err := os.CreateTemp("", "config.json")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	// Override the getConfigFile function to use the temporary file
	getConfigFile = func() (string, error) {
		return tmpfile.Name(), nil
	}

	// Create a new config
	cfg := &Config{
		URL:    "http://localhost:8080",
		APIKey: "test-api-key",
	}

	// Save the config
	if err := cfg.Save(); err != nil {
		t.Fatalf("failed to save config: %v", err)
	}

	// Load the config
	loadedCfg, err := Load()
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	// Check if the loaded config matches the original config
	if loadedCfg.URL != cfg.URL {
		t.Errorf("expected URL to be %s, but got %s", cfg.URL, loadedCfg.URL)
	}
	if loadedCfg.APIKey != cfg.APIKey {
		t.Errorf("expected APIKey to be %s, but got %s", cfg.APIKey, loadedCfg.APIKey)
	}
}
