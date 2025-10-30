package pwvault

import (
	"errors"
	"os"
	"path/filepath"
	"time"
)

type PassphraseConfig struct {
	KDF  string `json:"kdf,omitempty"`
	Salt string `json:"salt,omitempty"`
}

type PGPConfig struct {
	Recipients []string `json:"recipients,omitempty"`
}

type Config struct {
	Encryption string `json:"encryption"`
	PGPConfig
	PassphraseConfig
	CreatedAt time.Time `json:"created_at"`
}

const (
	vaultDirName   = "pwvault"
	configName     = "config.json"
	secretsDirName = "secrets"
)

func GetConfig() (*Config, error) {
	userDir, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}

	vaultPath := filepath.Join(userDir, vaultDirName)

	_, err = os.Stat(vaultPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			os.Create(vaultPath)
		}
		return nil, err
	}

	configPath := filepath.Join(userDir, vaultDirName, configName)
	secretsPath := filepath.Join(userDir, vaultDirName, secretsDirName)

	return nil, err
}

func (c *Config) Write() error {
}
