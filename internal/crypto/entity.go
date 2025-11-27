package crypto

import (
	"crypto/rand"
	"errors"
	"io"

	"golang.org/x/crypto/chacha20poly1305"
)

type crypto interface {
	Encrypt(w io.Writer, msg []byte) error
	Decrypt(r io.Reader) ([]byte, error)
}

type Encrypted struct {
	// nonce save to config
	Nonce []byte `yaml:nonce`
	// cipher needs to be written to .enc file
	Ciphertext []byte `yaml:"ciphertext"`
}

func Encrypt(key []byte, message []byte) (*Encrypted, error) {
	if len(key) != chacha20poly1305.KeySize {
		return nil, errors.New("key must be 256-bit (32 bytes) long")
	}

	aead, err := chacha20poly1305.NewX(key)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, chacha20poly1305.NonceSizeX)
	_, err = rand.Read(nonce)
	if err != nil {
		return nil, err
	}

	ciphertext := aead.Seal(nil, nonce, message, nil)

	return &Encrypted{
		Nonce:      nonce,
		Ciphertext: ciphertext,
	}, nil
}

func Decrypt(key []byte, data Encrypted) ([]byte, error) {
	aead, err := chacha20poly1305.NewX(key)
	if err != nil {
		return nil, err
	}
	return aead.Open(nil, data.Nonce, data.Ciphertext, nil)
}

func GenerateAEADKey() (key [chacha20poly1305.KeySize]byte, err error) {
	if _, err := rand.Read(key[:]); err != nil {
		return key, err
	}
	return key, nil
}

func GenerateKey(n int) ([]byte, error) {
	key := make([]byte, n)
	if _, err := rand.Read(key); err != nil {
		return key, err
	}
	return key, nil
}
