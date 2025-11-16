package config

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/Kostaaa1/pass/internal/fs"
)

// NOTE: symmetric keys should not be pushed to github, they are purely local based
type Symmetric struct {
	KDF  string `json:"kdf,omitempty"`
	Salt string `json:"salt,omitempty"`
}

type Asymmetric struct {
	GPG []string `json:"gpg,omitempty"`
	Age []string `json:"age,omitempty"`
}

type Recipients struct {
	Symmetric
	Asymmetric
}

type Config struct {
	DefaultEncryption string `json:"default_encryption"`
	Recipients
}

var (
	defaultFileName = ".config.json"
)

// it persists root path and reads the config file
func Read() (string, *Config) {
	root, err := fs.PersistRootPath()
	if err != nil {
		panic(err)
	}

	b, err := os.ReadFile(filepath.Join(root, defaultFileName))
	if err != nil {
		panic(err)
	}

	var conf *Config
	if err := json.Unmarshal(b, &conf); err != nil {
		panic(err)
	}

	return root, conf
}

func write(name string, c *Config) error {
	f, err := os.OpenFile(name, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0700)
	if err != nil {
		return err
	}

	b, err := json.MarshalIndent(c, "", " ")
	if err != nil {
		return err
	}

	if _, err := f.Write(b); err != nil {
		return err
	}

	return nil
}

// REVISIT
func Init(name *string, c *Config) (string, error) {
	root, err := fs.PersistRootPath()
	if err != nil {
		return "", err
	}

	if name != nil {
		root = filepath.Join(root, *name)
		if err := fs.Mkdir(root); err != nil {
			return "", err
		}
	}

	if c != nil {
		configPath := filepath.Join(root, defaultFileName)
		if err := write(configPath, c); err != nil {
			return "", err
		}
	}

	return root, nil
}
