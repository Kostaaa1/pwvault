package crypto

import (
	"crypto/rand"
	"errors"

	"golang.org/x/crypto/chacha20poly1305"
)

func EncryptXChaCha20Poly1305(key []byte, message []byte) (nonce []byte, ciphertext []byte, err error) {
	if key == nil {
		chacha, err := GenerateXChaChaKey()
		if err != nil {
			return nil, nil, err
		}
		key = chacha[:]
	}

	if len(key) != chacha20poly1305.KeySize {
		return nil, nil, errors.New("key size needs to be length of 32")
	}

	aead, err := chacha20poly1305.NewX(key[:])
	if err != nil {
		return nil, nil, err
	}

	nonce = make([]byte, chacha20poly1305.NonceSizeX)

	_, err = rand.Read(nonce)
	if err != nil {
		return nil, nil, err
	}

	ciphertext = aead.Seal(nil, nonce, message, nil)

	return nonce, ciphertext, nil
}

func DecryptXChaChaPoly1305(key, nonce, ciphertext []byte) ([]byte, error) {
	aead, err := chacha20poly1305.NewX(key)
	if err != nil {
		return nil, err
	}
	return aead.Open(nil, nonce, ciphertext, nil)
}

func GenerateXChaChaKey() (key [chacha20poly1305.KeySize]byte, err error) {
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
