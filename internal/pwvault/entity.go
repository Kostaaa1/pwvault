package pwvault

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Kostaaa1/pass/internal/config"
	"github.com/Kostaaa1/pass/internal/encryptor"
	"github.com/Kostaaa1/pass/internal/fileutil"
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

func Remove(name string) error {
	root, err := fileutil.RootPath()
	if err != nil {
		return err
	}
	path := filepath.Join(root, name)

	if info, err := os.Stat(path); err != nil && os.IsNotExist(err) {
		return fmt.Errorf("error: %s is not in password vault", name)
	} else if err == nil && info.IsDir() {
		return fmt.Errorf("rm: cannot remove '%s' - it is a directory", path)
	}

	t, err := getTypeFromPathname(path, name)
	if err != nil {
		return err
	}

	question := fmt.Sprintf("Are you sure you would like to delete %s? [y/N] ", name)

	answer, err := prompt.Confirm(question)
	if err != nil {
		return err
	}

	if answer {
		n := path + t.FileExt()
		fmt.Printf("rm: removed '%s'", n)
		return os.Remove(n)
	}

	return nil
}

func getTypeFromPathname(fullPath, name string) (encryptor.Type, error) {
	types := encryptor.ValidateFileType(fullPath)

	if len(types) == 0 {
		return -1, fmt.Errorf("error: %s is not in the password vault", name)
	}

	t := types[0]

	if len(types) > 1 {
		// TODO: prompt user to choose the option if multiple files are found.
		fmt.Println("prompting user to choose the type between: ", types)
		panic(errors.New("not implemented"))
	}

	return t, nil
}

func Read(name string) ([]byte, error) {
	root, err := fileutil.RootPath()
	if err != nil {
		return nil, err
	}
	fullPath := filepath.Join(root, name)

	info, err := os.Stat(fullPath)
	if err == nil && info.IsDir() {
		(tree.Tree{}).Print(fullPath, info.Name())
		return nil, nil
	}

	t, err := getTypeFromPathname(fullPath, name)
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
