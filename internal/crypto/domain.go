package crypto

import (
	"crypto/rand"

	"golang.org/x/crypto/chacha20poly1305"
)

type EncryptOpts struct {
	Force bool
	Armor bool
}

type crypto interface {
	Encrypt(dstPath string, recipients []string, payload []byte, params EncryptOpts) error
	Decrypt(srcPath string) ([]byte, error)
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

type Encrypted struct {
	// key needs to be encrypted by other wrappers
	Key []byte
	// nonce save to config
	Nonce []byte `yaml:nonce`
	// cipher needs to be written to .enc file
	Ciphertext []byte `yaml:"ciphertext"`
}

func Encrypt(plaintext []byte) (*Encrypted, error) {
	key := make([]byte, chacha20poly1305.KeySize)
	if _, err := rand.Read(key); err != nil {
		return nil, err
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

	// what is additional data here? shouild i use it? what is optional authenticated data AAD
	cipher := aead.Seal(nil, nonce, plaintext, nil)

	return &Encrypted{
		Key:        key,
		Nonce:      nonce,
		Ciphertext: cipher,
	}, nil
}

func Decrypt(data Encrypted) ([]byte, error) {
	aead, err := chacha20poly1305.NewX(data.Key)
	if err != nil {
		return nil, err
	}

	return aead.Open(nil, data.Nonce, data.Ciphertext, nil)
}

// func New(t Provider) crypto {
// 	var e crypto
// switch t {
// case TypeGPG:
// 	// e = NewGPG(recipients.GPG)
// 	// case EncryptionAge:
// 	// case EncryptionPass:
// }
// 	return e
// }

// Name is a file path. It is used to detect which type do exist for this file. It could be the keys where same path name can be inserted with different encryption provider: myemail@gmail.com.gpg or myemail@gmail.com.age. if there are more types for single name, user should be prompted to choose which one to use for decryption. if []Type is empty then there are not valid keys for this name.
// func ValidateEncProvider(name string) []Provider {
// 	// TODO: test for -1. no need to iterate over last
// 	var types []Provider
// 	for enc := Provider(0); enc < typeCount; enc++ {
// 		if enc.FileExt() != "" {
// 			n := name + enc.FileExt()
// 			if _, err := os.Stat(n); err == nil {
// 				types = append(types, enc)
// 			}
// 		}
// 	}
// 	return types
// }
