package config

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/Kostaaa1/pass/internal/fileutil"
)

var (
	defaultFileName = ".config.json"
)

func Read() (*Config, error) {
	// if name is provided, i want to read config closest to that name path
	// if not, read config from root

	root, err := fileutil.PersistRootPath()
	if err != nil {
		return nil, err
	}

	p := filepath.Join(root, defaultFileName)

	b, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}

	var c *Config
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, err
	}

	return c, nil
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

func SetupTree(name *string, c *Config) (string, error) {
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
