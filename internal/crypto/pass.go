package crypto

import (
	"io"

	"golang.org/x/crypto/argon2"
)

type kdf struct {
	Memory  uint32 `yaml:"memory"`
	Time    uint32 `yaml:"iterations"`
	Threads uint8  `yaml:"threads"`
	SaltLen uint32 `yaml:"salt_length"`
	KeyLen  uint32 `yaml:"key_length"`
}

func argonOWASPParams() kdf {
	return kdf{
		Memory:  64 * 1024,
		Threads: 2,
		Time:    3,
		SaltLen: 16,
		KeyLen:  32,
	}
}

type HashedPw struct {
	Hash []byte
	Salt []byte
}

type Password []byte

func (pw Password) Hash() (*HashedPw, error) {
	p := argonOWASPParams()

	salt, err := GenerateKey(int(p.SaltLen))
	if err != nil {
		return nil, err
	}

	return &HashedPw{
		Hash: argon2.IDKey(pw, salt, p.Time, p.Memory, p.Threads, p.KeyLen),
		Salt: salt,
	}, nil
}

func (pw Password) Clear() {
	for i := range pw {
		pw[i] = 0
	}
}

type passphrase struct {
}

func (pp *passphrase) Encrypt(w io.Writer, msg []byte) error {
	return nil
}

func (p *passphrase) Decrypt(r io.Reader) ([]byte, error) {
	return nil, nil
}
