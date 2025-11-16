package crypto

import (
	"errors"
	"strings"
)

type Provider int

const (
	TypeGPG Provider = iota
	TypeAge
	TypePass
	typeCount
)

func (e Provider) IsValid() bool {
	switch e {
	case TypeGPG, TypeAge, TypePass:
		return true
	default:
		return false
	}
}

func ProviderFromString(s string) (Provider, error) {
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

func (e Provider) String() string {
	switch e {
	case TypeGPG:
		return "gpg"
	case TypeAge:
		return "age"
	case TypePass:
		return "pw"
	default:
		return "unknown"
	}
}

func (e Provider) FileExt() string {
	return "." + e.String()
}
