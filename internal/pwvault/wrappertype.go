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
	t := backendType("")

	if len(rec) == 0 {
		t = typePass
	} else {
		if strings.HasPrefix(rec, "age") {
			t = typeAge
		} else {
			t = typeGPG
		}
	}

	if t == "" {
		return "", fmt.Errorf("failed to discover the backend type for recipient: %s", rec)
	}

	return t, nil
}
