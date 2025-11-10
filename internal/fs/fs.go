package fs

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

func RemoveWithEmptyEntries(root, path string) error {
	for {
		if root == path || path == "/" || path == "." {
			return nil
		}

		info, err := os.Stat(path)
		if err != nil {
			return fmt.Errorf("failed to stat %s: %v", path, err)
		}

		if !info.IsDir() {
			if err := os.Remove(path); err != nil {
				return fmt.Errorf("failed to remove path %s: %v", path, err)
			}
		} else {
			entries, err := os.ReadDir(path)
			if err != nil {
				return fmt.Errorf("failed to read dir %s: %v", path, err)
			}

			if len(entries) > 0 {
				return nil
			}

			if err := os.Remove(path); err != nil {
				return fmt.Errorf("failed to remove dir %s: %v", path, err)
			}
		}

		path = filepath.Dir(path)
	}
}
