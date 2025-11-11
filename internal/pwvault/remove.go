package pwvault

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Kostaaa1/pass/internal/fs"
	"github.com/Kostaaa1/pass/internal/prompt"
)

func Remove(name string, force, recursive bool) error {
	root, err := fs.RootPath()
	if err != nil {
		return err
	}
	path := filepath.Join(root, name)

	info, err := os.Stat(path)
	if err != nil && os.IsNotExist(err) {
		t, err := discoverEncryptionType(path, name)
		if err != nil {
			return err
		}
		path = path + t.FileExt()
	}

	answer := true

	if !force {
		question := fmt.Sprintf("Are you sure you would like to delete %s? [y/N] ", name)
		answer, err = prompt.Confirm(question)
		if err != nil {
			return err
		}
	}

	if answer {
		if recursive {
			if err := fs.WalkAndRemove(path); err != nil {
				return err
			}
		} else {
			if info != nil && info.IsDir() {
				return os.Remove(path)
			} else {
				fmt.Printf("rm: removed '%s'\n", path)
				return fs.RemoveWithEmptyEntries(root, path)
			}
		}
	}

	return nil
}
