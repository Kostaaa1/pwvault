package pwvault

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Kostaaa1/pass/internal/config"
	"github.com/Kostaaa1/pass/internal/encryptor"
	"github.com/Kostaaa1/pass/internal/fileutil"
)

type Data struct {
	Name string `json:"name"`
	Hash []byte `json:"hash"`
}

type Vault struct{}

func New() *Vault {
	return &Vault{}
}

func (v *Vault) Init(c *config.Config) error {
	if _, err := config.SetupTree(nil, c); err != nil {
		return fmt.Errorf("failed to initialize the config: %w\nn", err)
	}
	fmt.Println("Password vault initialized")
	return nil
}

func (v *Vault) Insert(name string, t encryptor.Type, pw []byte) error {
	sepID := strings.LastIndexByte(name, os.PathSeparator)
	dir := name[:sepID]
	filename := name[sepID+1:]

	dirWithRoot, err := config.SetupTree(&dir, nil)
	if err != nil {
		return err
	}

	e, err := encryptor.New(t)
	if err != nil {
		return err
	}

	path := filepath.Join(dirWithRoot, filename+t.FileExt())
	// Proveri da li ovaj fajl vec postoji, postavi pitanej za overwrite

	if err := e.Encrypt(path, pw); err != nil {
		return fmt.Errorf("failed to encrypt the password using %s: %w", t.String(), err)
	}

	return nil
}

func (v *Vault) Remove(name string) error {
	// root, err := fileutil.RootPath()
	// if err != nil {
	// 	return nil, err
	// }

	// path := filepath.Join(root, name)
	// if _, err := os.Stat(path); err != nil && os.IsNotExist(err) {
	// 	return
	// }
	return nil
}

func (v *Vault) Read(name string) ([]byte, error) {
	root, err := fileutil.RootPath()
	if err != nil {
		return nil, err
	}

	path := filepath.Join(root, name+".gpg")

	e, err := encryptor.New(encryptor.EncryptionGPG)
	if err != nil {
		return nil, err
	}

	decrypted, err := e.Decrypt(path)
	if err != nil {
		return nil, err
	}

	return decrypted, nil
}
