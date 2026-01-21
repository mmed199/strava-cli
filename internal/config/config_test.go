package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestGetConfigPath(t *testing.T) {
	tests := []struct {
		name     string
		filename string
	}{
		{
			name:     "yaml config file",
			filename: "config.yaml",
		},
		{
			name:     "json config file",
			filename: "config.json",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path, err := GetConfigPath(tt.filename)
			assert.NoError(t, err, "GetConfigPath() error = %v", err)

			home, _ := os.UserHomeDir()
			expected := filepath.Join(home, configDir, tt.filename)
			assert.Equal(t, expected, path)
		})
	}
}

func TestGetConfigDir(t *testing.T) {
	dir, err := GetConfigDir()
	assert.NoError(t, err, "GetConfigDir() error = %v", err)

	home, _ := os.UserHomeDir()
	expected := filepath.Join(home, configDir)
	assert.Equal(t, expected, dir, "GetConfigDir() dir = %v, want %v", dir, expected)
}

func TestConfig_IsTokenExpired(t *testing.T) {
	tests := []struct {
		name        string
		tokenExpiry time.Time
		want        bool
	}{
		{
			name:        "expired token - past",
			tokenExpiry: time.Now().Add(-1 * time.Hour),
			want:        true,
		},
		{
			name:        "expired token - within buffer",
			tokenExpiry: time.Now().Add(3 * time.Minute),
			want:        true,
		},
		{
			name:        "valid token - beyond buffer",
			tokenExpiry: time.Now().Add(10 * time.Minute),
			want:        false,
		},
		{
			name:        "valid token - far future",
			tokenExpiry: time.Now().Add(24 * time.Hour),
			want:        false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &Config{
				TokenExpiry: tt.tokenExpiry,
			}
			var got = c.IsTokenExpired()
			assert.Equal(t, tt.want, c.IsTokenExpired(), "Config.IsTokenExpired() = %v, want %v", got, tt.want)
		})
	}
}

func TestConfig_HasCredentials(t *testing.T) {
	tests := []struct {
		name         string
		clientID     string
		clientSecret string
		want         bool
	}{
		{
			name:         "has both credentials",
			clientID:     "client-id",
			clientSecret: "client-secret",
			want:         true,
		},
		{
			name:         "missing client ID",
			clientID:     "",
			clientSecret: "client-secret",
			want:         false,
		},
		{
			name:         "missing client secret",
			clientID:     "client-id",
			clientSecret: "",
			want:         false,
		},
		{
			name:         "missing both",
			clientID:     "",
			clientSecret: "",
			want:         false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &Config{
				ClientID:     tt.clientID,
				ClientSecret: tt.clientSecret,
			}
			var got = c.HasCredentials()
			assert.Equal(t, tt.want, got, "c.HasCredentials() = %v, want %v", got, tt.want)
		})
	}
}

func TestConfig_HasValidToken(t *testing.T) {
	tests := []struct {
		name        string
		accessToken string
		tokenExpiry time.Time
		want        bool
	}{
		{
			name:        "valid token",
			accessToken: "some-token",
			tokenExpiry: time.Now().Add(1 * time.Hour),
			want:        true,
		},
		{
			name:        "expired token",
			accessToken: "some-token",
			tokenExpiry: time.Now().Add(-1 * time.Hour),
			want:        false,
		},
		{
			name:        "empty token",
			accessToken: "",
			tokenExpiry: time.Now().Add(1 * time.Hour),
			want:        false,
		},
		{
			name:        "empty and expired",
			accessToken: "",
			tokenExpiry: time.Now().Add(-1 * time.Hour),
			want:        false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &Config{
				AccessToken: tt.accessToken,
				TokenExpiry: tt.tokenExpiry,
			}
			var got = c.HasValidToken()
			assert.Equal(t, tt.want, got, "c.HasValidToken() = %v, want %v", got, tt.want)
		})
	}
}

func TestUnmarshal(t *testing.T) {
	tests := []struct {
		name    string
		data    []byte
		isYaml  bool
		want    Config
		wantErr bool
	}{
		{
			name: "valid yaml",
			data: []byte(`client_id: "test-id"
client_secret: "test-secret"
access_token: "test-token"
refresh_token: "test-refresh"
athlete_id: 12345`),
			isYaml: true,
			want: Config{
				ClientID:     "test-id",
				ClientSecret: "test-secret",
				AccessToken:  "test-token",
				RefreshToken: "test-refresh",
				AthleteID:    12345,
			},
			wantErr: false,
		},
		{
			name:   "valid json",
			data:   []byte(`{"ClientID":"test-id","ClientSecret":"test-secret","AccessToken":"test-token","RefreshToken":"test-refresh","AthleteID":12345}`),
			isYaml: false,
			want: Config{
				ClientID:     "test-id",
				ClientSecret: "test-secret",
				AccessToken:  "test-token",
				RefreshToken: "test-refresh",
				AthleteID:    12345,
			},
			wantErr: false,
		},
		{
			name:    "invalid yaml",
			data:    []byte(`invalid: yaml: content`),
			isYaml:  true,
			wantErr: true,
		},
		{
			name:    "invalid json",
			data:    []byte(`{invalid json}`),
			isYaml:  false,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var cfg Config
			err := unmarshal(tt.data, &cfg, tt.isYaml)
			if tt.wantErr {
				assert.Error(t, err, "Unmarshal() error = %v, wantErr %v", err, tt.wantErr)
			} else {
				assert.NoError(t, err, "Unmarshal() error = %v", err)
				assert.EqualValues(t, tt.want, cfg, "Unmarshal() = %v, want %v", cfg, tt.want)
			}
		})
	}
}

func setupTestConfigDir(t *testing.T) (string, func()) {
	t.Helper()

	tmpDir, err := os.MkdirTemp("", "strava-cli-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}

	// Save original HOME and set new one
	origHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)

	cleanup := func() {
		os.Setenv("HOME", origHome)
		os.RemoveAll(tmpDir)
	}

	return tmpDir, cleanup
}

func TestConfig_Save(t *testing.T) {
	_, cleanup := setupTestConfigDir(t)
	defer cleanup()

	cfg := &Config{
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
		AccessToken:  "test-access-token",
		RefreshToken: "test-refresh-token",
		TokenExpiry:  time.Date(2026, 1, 19, 12, 0, 0, 0, time.UTC),
		AthleteID:    123456,
	}

	err := cfg.Save()
	assert.NoError(t, err, "Save() error = %v", err)

	// Verify file was created
	configPath, _ := GetConfigPath(configYamlFile)
	_, err = os.Stat(configPath)
	assert.False(t, os.IsNotExist(err), "Config.Save() did not create config file")

	// Verify file permissions
	info, err := os.Stat(configPath)
	assert.NoError(t, err, "Failed to stat config file: %v", err)
	assert.Equal(t, os.FileMode(0600), info.Mode().Perm(), "Config file permissions = %v, want %v", info.Mode().Perm(), os.FileMode(0600))
}

func TestLoad(t *testing.T) {
	t.Run("load yaml config", func(t *testing.T) {
		_, cleanup := setupTestConfigDir(t)
		defer cleanup()

		// First save a config
		cfg := &Config{
			ClientID:     "yaml-client-id",
			ClientSecret: "yaml-client-secret",
			AccessToken:  "yaml-access-token",
			RefreshToken: "yaml-refresh-token",
			TokenExpiry:  time.Date(2026, 1, 19, 12, 0, 0, 0, time.UTC),
			AthleteID:    789,
		}

		assert.NoError(t, cfg.Save(), "Failed to save config")

		// Now load it
		loaded, err := Load()
		assert.NoError(t, err, "Load() error = %v", err)
		assert.Equal(t, cfg, loaded, "Load() config")
	})

	t.Run("load json config fallback", func(t *testing.T) {
		tmpDir, cleanup := setupTestConfigDir(t)
		defer cleanup()

		// Create json config directly
		cfgDir := filepath.Join(tmpDir, ".strava-cli")
		if err := os.MkdirAll(cfgDir, 0700); err != nil {
			t.Fatalf("Failed to create config dir: %v", err)
		}

		jsonContent := `{"ClientID":"json-client-id","ClientSecret":"json-secret","AccessToken":"json-token","RefreshToken":"json-refresh","AthleteID":456}`
		jsonPath := filepath.Join(cfgDir, configJsonFile)
		assert.NoError(t, os.WriteFile(jsonPath, []byte(jsonContent), 0600), "Failed to write json config")
		loaded, err := Load()
		assert.NoError(t, err, "Load() error = %v", err)
		assert.Equal(t, "json-client-id", loaded.ClientID, "Load() ClientID = %v, want json-client-id", loaded.ClientID)
	})

	t.Run("load non-existent config", func(t *testing.T) {
		_, cleanup := setupTestConfigDir(t)
		defer cleanup()

		_, err := Load()
		assert.Error(t, err, "Load() expected error for non-existent config, got nil")
	})
}

func TestExists(t *testing.T) {
	t.Run("config exists - yaml", func(t *testing.T) {
		_, cleanup := setupTestConfigDir(t)
		defer cleanup()

		cfg := &Config{ClientID: "test"}
		cfg.Save()
		assert.True(t, Exists(), "Exists() expected true")
	})

	t.Run("config exists - json", func(t *testing.T) {
		tmpDir, cleanup := setupTestConfigDir(t)
		defer cleanup()

		cfgDir := filepath.Join(tmpDir, ".strava-cli")
		os.MkdirAll(cfgDir, 0700)
		jsonPath := filepath.Join(cfgDir, configJsonFile)
		os.WriteFile(jsonPath, []byte(`{}`), 0600)

		assert.True(t, Exists(), "Exists() = false, want true for json config")
	})

	t.Run("config does not exist", func(t *testing.T) {
		_, cleanup := setupTestConfigDir(t)
		defer cleanup()

		assert.False(t, Exists(), "Exists() expected false")
	})
}

func TestDelete(t *testing.T) {
	t.Run("delete existing config", func(t *testing.T) {
		_, cleanup := setupTestConfigDir(t)
		defer cleanup()

		cfg := &Config{ClientID: "test"}
		cfg.Save()

		err := Delete()
		assert.NoError(t, err, "Delete() error = %v", err)

		configPath, _ := GetConfigPath(configYamlFile)
		_, err = os.Stat(configPath)
		assert.True(t, os.IsNotExist(err), "Delete() did not remove config file")
	})

	t.Run("delete non-existent config", func(t *testing.T) {
		_, cleanup := setupTestConfigDir(t)
		defer cleanup()

		err := Delete()
		assert.NoError(t, err, "Delete() error = %v, want nil for non-existent file", err)
	})
}
