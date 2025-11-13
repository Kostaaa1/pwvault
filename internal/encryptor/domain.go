package encryptor

import (
	"errors"
	"os"
	"strings"

	"github.com/Kostaaa1/pass/internal/config"
)

type Type int

const (
	TypeGPG Type = iota
	TypeAge
	TypePass
	typeCount
)

func (e Type) IsVaild() bool {
	switch e {
	case TypeGPG, TypeAge, TypePass:
		return true
	default:
		return false
	}
}

func TypeFromString(s string) (Type, error) {
	switch strings.ToLower(s) {
	case "gpg":
		return TypeGPG, nil
	case "age":
		return TypeAge, nil
	case "pass", "pw", "passphrase", "password":
		return TypePass, nil
	}
	return -1, errors.New("invalid encryption type")
}

func (e Type) String() string {
	switch e {
	case TypeGPG:
		return "gpg"
	case TypeAge:
		return "age"
	case TypePass:
		return "pw"
	}
	return ""
}

func (e Type) FileExt() string {
	return "." + e.String()
}

type EncryptParams struct {
	Force bool
	Armor bool
}

type Encryptor interface {
	Encrypt(dstPath string, msg []byte, params EncryptParams) error
	Decrypt(srcPath string) ([]byte, error)
}

func New(t Type) (Encryptor, error) {
	conf := config.Read()

	var e Encryptor

	switch t {
	case TypeGPG:
		e = newGPGEncryptor(conf.GPG)
		// case EncryptionAge:
		// case EncryptionPass:
	}

	return e, nil
}

// Name is a file path. It is used to detect which type do exist for this file. It could be the keys where same path name can be inserted with different encryption backend: myemail@gmail.com.gpg or myemail@gmail.com.age. if there are more types for single name, user should be prompted to choose which one to use for decryption. if []Type is empty then there are not valid keys for this name.
func ValidateFileType(name string) []Type {
	// TODO: test for -1. no need to iterate over last
	var types []Type
	for t := Type(0); t < typeCount; t++ {
		if t.FileExt() != "" {
			n := name + t.FileExt()
			if _, err := os.Stat(n); err == nil {
				types = append(types, t)
			}
		}
	}
	return types
}
