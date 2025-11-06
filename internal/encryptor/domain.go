package encryptor

import (
	"errors"
	"os"
	"strings"

	"github.com/Kostaaa1/pass/internal/config"
)

type Type int

const (
	GPG Type = iota
	Age
	Pass
	last
)

func (e Type) IsVaild() bool {
	switch e {
	case GPG, Age, Pass:
		return true
	default:
		return false
	}
}

func TypeFromString(s string) (Type, error) {
	switch strings.ToLower(s) {
	case "gpg":
		return GPG, nil
	case "age":
		return Age, nil
	case "pass", "pw", "passphrase", "password":
		return Pass, nil
	}
	return -1, errors.New("invalid encryption type")
}

func (e Type) String() string {
	switch e {
	case GPG:
		return "gpg"
	case Age:
		return "age"
	case Pass:
		return "pw"
	}
	return ""
}

func (e Type) FileExt() string {
	return "." + e.String()
}

type Encryptor interface {
	Decrypt(filename string) ([]byte, error)
	Encrypt(filename string, msg []byte) error
}

func New(t Type) (Encryptor, error) {
	conf := config.Read()

	var e Encryptor

	switch t {
	case GPG:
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
	for t := Type(0); t < last; t++ {
		if t.FileExt() != "" {
			n := name + t.FileExt()
			if _, err := os.Stat(n); err == nil {
				types = append(types, t)
			}
		}
	}
	return types
}
