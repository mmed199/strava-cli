package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"
)

const (
	configDir      = ".strava-cli"
	configYamlFile = "config.yaml"
	configJsonFile = "config.json"
)

// Config holds the application configuration
type Config struct {
	ClientID     string    `yaml:"client_id"`
	ClientSecret string    `yaml:"client_secret"`
	AccessToken  string    `yaml:"access_token"`
	RefreshToken string    `yaml:"refresh_token"`
	TokenExpiry  time.Time `yaml:"token_expiry"`
	AthleteID    int64     `yaml:"athlete_id,omitempty"`
}

// GetConfigPath returns the full path to the config file
func GetConfigPath(filname string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}
	return filepath.Join(home, configDir, filname), nil
}

// GetConfigDir returns the config directory path
func GetConfigDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}
	return filepath.Join(home, configDir), nil
}

// Load reads the config from disk
func Load() (*Config, error) {
	var isYaml = true
	configPath, err := GetConfigPath(configYamlFile)
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(configPath)
	if err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	if os.IsNotExist(err) {
		isYaml = false
		configPath, err = GetConfigPath(configJsonFile)
		if err != nil {
			return nil, err
		}
		data, err = os.ReadFile(configPath)
		if err != nil {
			if os.IsNotExist(err) {
				return nil, fmt.Errorf("config file not found: %w", err)
			}
			return nil, fmt.Errorf("failed to read config: %w", err)
		}
	}

	var cfg Config
	if err := unmarshal(data, &cfg, isYaml); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	return &cfg, nil
}

func unmarshal(data []byte, cfg *Config, isYaml bool) error {
	if isYaml {
		return yaml.Unmarshal(data, &cfg)
	}

	return json.Unmarshal(data, &cfg)
}

// Save writes the config to disk
func (c *Config) Save() error {
	configDir, err := GetConfigDir()
	if err != nil {
		return err
	}

	// Create config directory if it doesn't exist
	if err := os.MkdirAll(configDir, 0700); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	configPath, err := GetConfigPath(configYamlFile)
	if err != nil {
		return err
	}

	data, err := yaml.Marshal(c)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	// Write with restricted permissions (owner read/write only)
	if err := os.WriteFile(configPath, data, 0600); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	return nil
}

// Exists checks if the config file exists
func Exists() bool {
	configPath, err := GetConfigPath(configYamlFile)
	if err != nil {
		return false
	}
	_, err = os.Stat(configPath)

	if err != nil {
		configPath, err = GetConfigPath(configJsonFile)
		if err != nil {
			return false
		}

		_, err = os.Stat(configPath)
	}

	return err == nil
}

// Delete removes the config file
func Delete() error {
	configPath, err := GetConfigPath(configYamlFile)

	if err != nil {
		return err
	}

	if err := os.Remove(configPath); err != nil {
		if os.IsNotExist(err) {
			return nil // Already deleted
		}
		return fmt.Errorf("failed to delete config: %w", err)
	}
	return nil
}

// IsTokenExpired checks if the access token has expired
func (c *Config) IsTokenExpired() bool {
	// Add a small buffer (5 minutes) to avoid edge cases
	return time.Now().Add(5 * time.Minute).After(c.TokenExpiry)
}

// HasCredentials checks if client credentials are configured
func (c *Config) HasCredentials() bool {
	return c.ClientID != "" && c.ClientSecret != ""
}

// HasValidToken checks if we have a valid (non-expired) access token
func (c *Config) HasValidToken() bool {
	return c.AccessToken != "" && !c.IsTokenExpired()
}
