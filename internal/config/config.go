package config

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/Kostaaa1/pass/internal/fileutil"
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

type Secrets struct {
	Symmetric
	Asymmetric
}

type Config struct {
	DefaultEncryption string `json:"default_encryption"`
	Secrets
}

var (
	defaultFileName = ".config.json"
)

func Read() *Config {
	root, err := fileutil.PersistRootPath()
	if err != nil {
		panic(err)
	}

	p := filepath.Join(root, defaultFileName)

	b, err := os.ReadFile(p)
	if err != nil {
		panic(err)
	}

	var c *Config
	if err := json.Unmarshal(b, &c); err != nil {
		panic(err)
	}

	return c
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

func Init(name *string, c *Config) (string, error) {
	root, err := fileutil.PersistRootPath()
	if err != nil {
		return "", err
	}

	if name != nil {
		root = filepath.Join(root, *name)
		if err := fileutil.Mkdir(root); err != nil {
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
