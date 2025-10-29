package internal

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

var (
	minLen    = 8
	ErrMinLen = fmt.Errorf("password needs to be at least: %d characters long", minLen)
)

func GeneratePW(n int) (string, error) {
	// handle pw limit
	if n < minLen {
		return "", ErrMinLen
	}

	buf := make([]byte, n)

	if _, err := rand.Read(buf); err != nil {
		return "", err
	}

	return hex.EncodeToString(buf), nil
}
