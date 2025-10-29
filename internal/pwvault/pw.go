package pwvault

import (
	"crypto/rand"

	"golang.org/x/crypto/argon2"
)

type params struct {
	memory      uint32
	iterations  uint32
	parallelism uint8
	saltLen     uint32
	keyLen      uint32
}

func defaultOWASPParams() *params {
	return &params{
		memory:      19 * 1024 * 1024,
		iterations:  2,
		parallelism: 1,
		saltLen:     16,
	}
}

func generateFromPassword(pw string, p *params) {
	argon2.IDKey([]byte(pw), generateRandBytes(p.saltLen))
}

func generateRandBytes(n uint32) ([]byte, error) {
	b := make([]byte, n)

	_, err := rand.Read(b)
	if err != nil {
		return nil, err
	}

	return b, nil
}
