package pwvault

import (
	"crypto/rand"

	"golang.org/x/crypto/argon2"
)

type HashConfig struct {
	memory      uint32
	iterations  uint32
	parallelism uint8
	saltLen     uint32
	keyLen      uint32
}

func defaultOWASPConfig() *HashConfig {
	return &HashConfig{
		memory:      19 * 1024 * 1024,
		iterations:  2,
		parallelism: 1,
		saltLen:     16,
		keyLen:      32,
	}
}

func generateFromPassword(pw string, p *HashConfig) ([]byte, error) {
	if p == nil {
		p = defaultOWASPConfig()
	}

	salt, err := generateRandBytes(p.saltLen)
	if err != nil {
		return nil, err
	}

	return argon2.IDKey([]byte(pw), salt, p.iterations, p.memory, p.parallelism, p.memory), nil
}

func generateRandBytes(n uint32) ([]byte, error) {
	b := make([]byte, n)

	_, err := rand.Read(b)
	if err != nil {
		return nil, err
	}

	return b, nil
}
