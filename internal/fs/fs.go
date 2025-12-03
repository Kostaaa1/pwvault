package fs

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/Kostaaa1/pass/internal/crypto"
	"gopkg.in/yaml.v3"
)

var (
	defaultRootName    = ".pwvault"
	globalMetadataName = "global.meta.yaml"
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

func ReadGlobalMetadata() (md *crypto.Metadata, err error) {
	root, err := RootPath()
	if err != nil {
		return nil, err
	}

	md, err = ReadMetadata(filepath.Join(root, globalMetadataName))
	if err != nil {
		return nil, err
	}

	return md, nil
}

func ReadMetadata(p string) (md *crypto.Metadata, err error) {
	f, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	if err := yaml.NewDecoder(f).Decode(&md); err != nil {
		return nil, err
	}

	return md, nil
}

func WriteFile(filename string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(filename), filepath.Base(filename)+".tmp")
	if err != nil {
		return err
	}

	name := tmp.Name()
	defer os.Remove(name)
	defer tmp.Close()

	if _, err := tmp.Write(data); err != nil {
		return err
	}

	if err = tmp.Sync(); err != nil {
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	if err = os.Rename(tmp.Name(), filename); err != nil {
		return err
	}

	return nil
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
