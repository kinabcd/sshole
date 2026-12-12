package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/crypto/bcrypt"
)

// DefaultListen is used when no config.json exists yet.
const DefaultListen = ":22007"

type ServerConfig struct {
	Listen       string `json:"listen"`
	PasswordHash string `json:"passwordHash,omitempty"`
	// WorkDir is the directory sessions start in. Empty means the user's
	// home directory; see ResolveWorkDir for the accepted forms.
	WorkDir string `json:"workDir,omitempty"`
}

// Load reads config.json from dir. If it doesn't exist yet, it is created
// with default settings and no password.
func Load(dir string) (*ServerConfig, error) {
	path := filepath.Join(dir, "config.json")

	data, err := os.ReadFile(path)
	if err == nil {
		cfg := &ServerConfig{}
		if err := json.Unmarshal(data, cfg); err != nil {
			return nil, fmt.Errorf("parse %s: %w", path, err)
		}
		if cfg.Listen == "" {
			cfg.Listen = DefaultListen
		}
		return cfg, nil
	}
	if !os.IsNotExist(err) {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}

	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("create %s: %w", dir, err)
	}
	cfg := &ServerConfig{Listen: DefaultListen}
	if err := save(path, cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

// SetPassword replaces the login password stored in dir's config.json. Other
// settings are kept; if config.json doesn't exist yet it is created with
// defaults.
func SetPassword(dir, password string) error {
	if password == "" {
		return fmt.Errorf("password must not be empty")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}
	return update(dir, func(cfg *ServerConfig) { cfg.PasswordHash = string(hash) })
}

// ClearPassword removes the login password from dir's config.json, which
// disables password login. Other settings are kept.
func ClearPassword(dir string) error {
	return update(dir, func(cfg *ServerConfig) { cfg.PasswordHash = "" })
}

// update applies fn to dir's config.json and saves it, creating the file
// with defaults if it doesn't exist yet.
func update(dir string, fn func(*ServerConfig)) error {
	path := filepath.Join(dir, "config.json")

	cfg := &ServerConfig{Listen: DefaultListen}
	data, err := os.ReadFile(path)
	switch {
	case err == nil:
		if err := json.Unmarshal(data, cfg); err != nil {
			return fmt.Errorf("parse %s: %w", path, err)
		}
	case os.IsNotExist(err):
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return fmt.Errorf("create %s: %w", dir, err)
		}
	default:
		return fmt.Errorf("read %s: %w", path, err)
	}

	fn(cfg)
	return save(path, cfg)
}

func save(path string, cfg *ServerConfig) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}
