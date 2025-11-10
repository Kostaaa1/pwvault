package pwvault

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Kostaaa1/pass/internal/config"
	"github.com/Kostaaa1/pass/internal/encryptor"
	"github.com/Kostaaa1/pass/internal/fs"
	"github.com/Kostaaa1/pass/internal/prompt"
	"github.com/Kostaaa1/pass/pkg/tree"
)

type Data struct {
	Name string `json:"name"`
	Hash []byte `json:"hash"`
}

func Init(c *config.Config) error {
	if _, err := config.Init(nil, c); err != nil {
		return fmt.Errorf("failed to initialize the config: %w\nn", err)
	}
	fmt.Println("Password vault initialized")
	return nil
}

func Insert(name string, t encryptor.Type, pw []byte) error {
	sepID := strings.LastIndexByte(name, os.PathSeparator)
	dir := name[:sepID]
	filename := name[sepID+1:]

	dirWithRoot, err := config.Init(&dir, nil)
	if err != nil {
		return err
	}
	path := filepath.Join(dirWithRoot, filename+t.FileExt())

	e, err := encryptor.New(t)
	if err != nil {
		return err
	}

	if err := e.Encrypt(path, pw); err != nil {
		return err
	}

	return nil
}

func Remove(name string, force, recursive bool) error {
	root, err := fs.RootPath()
	if err != nil {
		return err
	}
	path := filepath.Join(root, name)

	if info, err := os.Stat(path); err == nil {
		if info.IsDir() {
			return fmt.Errorf("failed to remove %s: is a directory", path)
		}
	}

	t, err := discoverEncryptionType(path, name)
	if err != nil {
		return err
	}

	path = path + t.FileExt()
	answer := true

	if !force {
		question := fmt.Sprintf("Are you sure you would like to delete %s? [y/N] ", name)
		answer, err = prompt.Confirm(question)
		if err != nil {
			return err
		}
	}

	if answer {
		fmt.Printf("rm: removed '%s'\n", path)
		// delete file and delete all empty parent dirs up to root
		return fs.RemoveWithEmptyEntries(root, path)
	}

	return nil
}

func discoverEncryptionType(fullPath, name string) (encryptor.Type, error) {
	types := encryptor.ValidateFileType(fullPath)

	if len(types) == 0 {
		return -1, fmt.Errorf("error: %s is not in the password vault", name)
	}

	t := types[0]

	if len(types) > 1 {
		fmt.Println("prompting user to choose the type between: ", types)
		panic("TODO: multiple encryption types detected for this name. NOT IMPLEMENTED")
	}

	return t, nil
}

func Read(name string) ([]byte, error) {
	root, err := fs.RootPath()
	if err != nil {
		return nil, err
	}
	fullPath := filepath.Join(root, name)

	info, err := os.Stat(fullPath)
	if err == nil && info.IsDir() {
		(tree.Tree{}).Print(fullPath, info.Name())
		return nil, nil
	}

	t, err := discoverEncryptionType(fullPath, name)
	if err != nil {
		return nil, err
	}

	fullPath = fullPath + t.FileExt()

	e, err := encryptor.New(t)
	if err != nil {
		return nil, err
	}

	decrypted, err := e.Decrypt(fullPath)
	if err != nil {
		return nil, err
	}

	return decrypted, nil
}
