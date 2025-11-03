package fileutil

import (
	"fmt"
	"os"
	"path/filepath"
)

var (
	defaultRootName = ".pwvault"
)

func Mkdir(name string) error {
	_, err := os.Stat(name)
	if err != nil && os.IsNotExist(err) {
		if err := os.MkdirAll(name, 0700); err != nil {
			return err
		}
		fmt.Printf("mkdir: created directory '%s'\n", name)
	}
	return nil
}

func RootPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, defaultRootName), nil
}

func PersistRootPath() (string, error) {
	root, err := RootPath()
	if err != nil {
		return "", err
	}

	if err := Mkdir(root); err != nil {
		return "", err
	}

	return root, nil
}
