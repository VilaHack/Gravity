// Package config contains config related logic
package config

import (
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"go.yaml.in/yaml/v4"
)

//go:embed default.yaml
var defaultConfigYAML []byte

const (
	dir = "/etc/gravity/config.yaml"
)

type BucketConfig struct {
	DefaultMaxSize     string   `yaml:"default_max_size"`
	DefaultMaxFileSize string   `yaml:"default_max_file_size"`
	AllowedMIMETypes   []string `yaml:"allowed_mime_types"`
}

type Config struct {
	Port             int          `yaml:"port"`
	StorageDirectory string       `yaml:"storage_directory"`
	BucketConfig     BucketConfig `yaml:"bucket"`
	Database         string       `yaml:"database"`
}

func overridePath() (string, error) {
	if p := os.Getenv("GRAVITY_CONFIG"); p != "" {
		return p, nil
	}
	return filepath.Join(dir, "gravity", "config.yaml"), nil
}

func LoadConfig() (*Config, error) {
	var cfg Config

	if err := yaml.Load(defaultConfigYAML, &cfg); err != nil {
		return nil, fmt.Errorf("load embedded default config: %w", err)
	}

	overridePath, err := overridePath()
	if err != nil {
		return nil, err
	}

	b, err := os.ReadFile(overridePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return &cfg, nil
		}
		return nil, fmt.Errorf("read override config %s: %w", overridePath, err)
	}

	if err := yaml.Load(b, &cfg); err != nil {
		return nil, fmt.Errorf("parse override config %s: %w", overridePath, err)
	}

	return &cfg, nil
}
