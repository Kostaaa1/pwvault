package crypto

import (
	"fmt"
	"strings"
)

// type wrapperType int

// const (
// 	TypeGPG wrapperType = iota
// 	TypeAge
// 	TypePass
// 	typeCount
// )

type backendType string

const (
	typeGPG  backendType = "gpg"
	typeAge  backendType = "age"
	typePass backendType = "passphrase"
)

func (t backendType) dekEncryptor(recipients []string) crypto {
	var e crypto

	switch t {
	case typeAge:
		e = &age{recipients: recipients}
	case typeGPG:
		e = &gpg{recipients: recipients, armor: true}
	case typePass:
		e = &passphrase{}
	}

	return e
}

func DiscoverBackendType(rec *string) (backendType, error) {
	t := backendType("")

	if rec == nil || *rec == "" {
		t = typePass
	} else {
		if strings.HasPrefix(*rec, "age") {
			t = typeAge
		} else {
			t = typeGPG
		}
	}

	if t == "" {
		return "", fmt.Errorf("failed to discover the backend type for recipient: %s", *rec)
	}

	return t, nil
}
