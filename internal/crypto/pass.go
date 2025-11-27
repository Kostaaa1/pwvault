package crypto

import (
	"io"

	"golang.org/x/crypto/argon2"
)

type passphrase struct {
	ps Password
}

func defaultOWASPParams() KDF {
	return KDF{
		Memory:     64 * 1024,
		Thread:     2,
		Iterations: 3,
		SaltLen:    16,
		KeyLen:     32,
	}
}

type Password []byte

func (pw Password) Hash() ([]byte, error) {
	p := defaultOWASPParams()

	salt, err := GenerateKey(int(p.SaltLen))
	if err != nil {
		return nil, err
	}

	return argon2.IDKey(pw, salt, p.Iterations, p.Memory, p.Thread, p.KeyLen), nil
}

func (p *passphrase) Encrypt(w io.Writer, msg []byte) error {
	return nil
}

func (p *passphrase) Decrypt(r io.Reader) ([]byte, error) {
	return nil, nil
}
