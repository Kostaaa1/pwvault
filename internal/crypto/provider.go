package crypto

import (
	"errors"
	"strings"
)

type WrapperType int

const (
	TypeGPG WrapperType = iota
	TypeAge
	TypePass
	typeCount
)

// func InitWrapperMap() map[WrapperType]Wrapper {
// 	return make(map[WrapperType]Wrapper, typeCount)
// }

func (e WrapperType) IsValid() bool {
	switch e {
	case TypeGPG, TypeAge, TypePass:
		return true
	default:
		return false
	}
}

func WrapperTypeFromString(s string) (WrapperType, error) {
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

func (e WrapperType) String() string {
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

func (e WrapperType) FileExt() string {
	return "." + e.String()
}
