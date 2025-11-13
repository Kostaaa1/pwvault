package fs

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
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

func WalkAndRemove(dirPath string) error {
	info, err := os.Stat(dirPath)
	if err != nil && os.IsNotExist(err) {
		return fmt.Errorf("directory does not exist: %s", dirPath)
	}

	if !info.IsDir() {
		return fmt.Errorf("input path is not directory: %s", dirPath)
	}

	var dirs []string

	err = filepath.Walk(dirPath, func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if strings.HasPrefix(filepath.Base(path), ".") {
			return nil
		}
		if info.IsDir() {
			dirs = append(dirs, path)
			return nil
		}
		fmt.Printf("removed '%s'\n", path)
		return os.Remove(path)
	})

	if err != nil {
		return err
	}

	for i := len(dirs) - 1; i >= 0; i-- {
		dir := dirs[i]
		fmt.Printf("removed directory '%s'\n", dir)
		_ = os.Remove(dir)
	}

	return nil
}

// Removes all entries from path (up until the root) and removes all empty directories along the way. if will break if parent directory is not empty.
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

		fmt.Printf("rm: '%s'\n", path)
		path = filepath.Dir(path)
	}
}
