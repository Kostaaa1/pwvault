package pwvault

import (
	"fmt"
	"strings"

	"github.com/Kostaaa1/pass/internal/pwvault/crypto"
)

type backendType string

const (
	typeGPG  backendType = "gpg"
	typeAge  backendType = "age"
	typePass backendType = "passphrase"
)

func (t backendType) encryptor(recipients []string) encryptor {
	var e encryptor
	switch t {
	case typeAge:
		// e = crypto.NewAgeEncryptor(recipients, "", true)
	case typeGPG:
		e = crypto.NewGPGEncryptor(recipients, false)
	case typePass:
		// e = &Passphrase{}
	}
	return e
}

func discoverBackendType(rec string) (backendType, error) {
	switch {
	case strings.HasPrefix(rec, "age"):
		return typeAge, nil
	case strings.HasPrefix(rec, crypto.PassphraseHashPrefix):
		return typePass, nil
	case len(rec) > 0:
		return typeGPG, nil
	default:
		return "", fmt.Errorf("failed to discover the backend type for recipient: %s", rec)
	}
}
