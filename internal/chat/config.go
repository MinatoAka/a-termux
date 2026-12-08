package chat

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Config struct {
	ActiveModel  string `json:"active_model"`
	SystemPrompt string `json:"system_prompt,omitempty"` // kosong = pakai prompt bawaan
}

func ConfigPath() string {
	h, err := os.UserHomeDir()
	if err != nil {
		h = "/tmp"
	}
	return filepath.Join(h, ".config", "a-termux", "config.json")
}

// LoadConfig membaca config aktif dari ~/.config/a-termux/config.json.
func LoadConfig() (*Config, error) {
	return loadConfig()
}

func loadConfig() (*Config, error) {
	data, err := os.ReadFile(ConfigPath())
	if err != nil {
		return nil, err
	}
	var c Config
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, err
	}
	return &c, nil
}

// SaveConfig menyimpan model aktif ke config.
func SaveConfig(cfg *Config) error {
	dir := filepath.Dir(ConfigPath())
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(ConfigPath(), data, 0o600)
}
