// Package config contains config related logic
package config

import (
	_ "embed"
	"errors"
	"fmt"
	"os"

	"go.yaml.in/yaml/v4"
)

const (
	listenAddr   = "127.0.0.1:50051"
	storageDir   = "/var/lib/gravity/files"
	databasePath = "/var/lib/gravity/db/gravity.db"
	configPath   = "/etc/gravity/config.yaml"
)

type Config struct {
	ListenAddr       string
	StorageDirectory string
	Database         string
}

func getConfigPath() string {
	if p := os.Getenv("GRAVITY_CONFIG"); p != "" {
		return p
	}
	return configPath
}

func LoadConfig() (Config, error) {
	cfg := Config{
		ListenAddr:       listenAddr,
		StorageDirectory: storageDir,
		Database:         databasePath,
	}

	overridePath := getConfigPath()

	b, err := os.ReadFile(overridePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return cfg, nil
		}
		return Config{}, fmt.Errorf("config: read override config %s: %w", overridePath, err)
	}

	if err := yaml.Load(b, &cfg); err != nil {
		return Config{}, fmt.Errorf("config: parse override config %s: %w", overridePath, err)
	}

	return cfg, nil
}
