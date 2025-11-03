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

func (v *Vault) Insert(name string, t encryptor.Type, pw string) error {
	sepID := strings.LastIndexByte(name, os.PathSeparator)
	dir := name[:sepID]
	filename := name[sepID+1:]

	dirWithRoot, err := config.SetupTree(&dir, nil)
	if err != nil {
		return err
	}

	encryptPath := filepath.Join(dirWithRoot, filename+t.FileExt())

	// Proveri da li ovaj fajl vec postoji, postavi pitanej za overwrite

	e, err := encryptor.New(encryptPath, t)
	if err != nil {
		return err
	}

	if err := e.Encrypt(pw); err != nil {
		return fmt.Errorf("failed to encrypt the password using %s: %w", t.String(), err)
	}

	return nil
}

func (v *Vault) Read(name string) (string, error) {
	root, err := fileutil.RootPath()
	if err != nil {
		return "", err
	}

	p := filepath.Join(root, name)

	fmt.Println(p)

	return "", nil
}
