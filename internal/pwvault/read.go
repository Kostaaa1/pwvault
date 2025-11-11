package pwvault

import (
	"os"
	"path/filepath"

	"github.com/Kostaaa1/pass/internal/encryptor"
	"github.com/Kostaaa1/pass/internal/fs"
	"github.com/Kostaaa1/pass/pkg/tree"
)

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
