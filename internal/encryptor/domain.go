package encryptor

import (
	"errors"

	"github.com/Kostaaa1/pass/internal/config"
)

type Type string

const (
	EncryptionGPG  Type = "gpg"
	EncryptionAge  Type = "age"
	EncryptionPass Type = "passphrase"
)

func (e Type) IsValid() bool {
	switch e {
	case EncryptionGPG, EncryptionAge, EncryptionPass:
		return true
	default:
		return false
	}
}

func (e Type) String() string {
	return string(e)
}

func (e Type) FileExt() string {
	switch e {
	case EncryptionGPG:
		return ".gpg"
	case EncryptionAge:
		return ".age"
	case EncryptionPass:
		return ".pw"
	}
	return ""
}

type Encryptor interface {
	Decrypt(filename string) ([]byte, error)
	Encrypt(filename string, msg []byte) error
}

func New(t Type) (Encryptor, error) {
	// ensure that pathname has extension based on type
	c, err := config.Read()
	if err != nil {
		return nil, err
	}

	var e Encryptor

	switch t {
	case EncryptionGPG:
		e = newGPGEncryptor(c.GPG)
		// case EncryptionAge:
		// case EncryptionPass:
	}

	if e == nil {
		return nil, errors.New("invalid encryption type")
	}

	return e, nil
}
