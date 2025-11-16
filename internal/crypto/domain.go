package crypto

import (
	"os"

	"github.com/Kostaaa1/pass/internal/config"
)

type EncryptOpts struct {
	Force bool
	Armor bool
}

type crypto interface {
	Encrypt(dstPath string, msg []byte, params EncryptOpts) error
	Decrypt(srcPath string) ([]byte, error)
}

func New(t Provider, recipients config.Recipients) crypto {
	var e crypto
	switch t {
	case TypeGPG:
		e = NewGPG(recipients.GPG)
		// case EncryptionAge:
		// case EncryptionPass:
	}
	return e
}

// Name is a file path. It is used to detect which type do exist for this file. It could be the keys where same path name can be inserted with different encryption provider: myemail@gmail.com.gpg or myemail@gmail.com.age. if there are more types for single name, user should be prompted to choose which one to use for decryption. if []Type is empty then there are not valid keys for this name.
func ValidateEncProvider(name string) []Provider {
	// TODO: test for -1. no need to iterate over last
	var types []Provider
	for enc := Provider(0); enc < typeCount; enc++ {
		if enc.FileExt() != "" {
			n := name + enc.FileExt()
			if _, err := os.Stat(n); err == nil {
				types = append(types, enc)
			}
		}
	}
	return types
}
