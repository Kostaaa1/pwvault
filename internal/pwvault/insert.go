package pwvault

import (
	"os"
	"path/filepath"

	"github.com/Kostaaa1/pass/internal/crypto"
	"github.com/Kostaaa1/pass/internal/fs"
)

type InsertParams struct {
	Provider crypto.Provider
	Path     string
	Msg      []byte
	Opts     crypto.EncryptOpts
}

func (v *Vault) Insert(params InsertParams) error {
	if err := fs.Mkdir(filepath.Dir(params.Path)); err != nil {
		return err
	}

	e := crypto.New(params.Provider, v.config.Recipients)
	if err := e.Encrypt(params.Path, params.Msg, params.Opts); err != nil {
		return err
	}

	if err := os.Chmod(params.Path, 0600); err != nil {
		return err
	}

	return nil
}
