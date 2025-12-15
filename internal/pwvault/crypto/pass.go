package crypto

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"strings"

	"golang.org/x/crypto/argon2"
)

var (
	PassphraseHashPrefix   = "$argon2id"
	ErrInvalidFormat       = errors.New("encoded hash is not in the correct format")
	ErrIncompatibleVersion = errors.New("incompatible version of argon2")
)

type KDF struct {
	Memory  uint32 `yaml:"memory"`
	Time    uint32 `yaml:"iterations"`
	Threads uint8  `yaml:"threads"`
	SaltLen uint32 `yaml:"salt_length"`
	KeyLen  uint32 `yaml:"key_length"`
}
type Passphrase struct {
	pwhash []byte
	nonce  []byte
}

func (p *Passphrase) Encrypt(ctx context.Context, w io.Writer, msg []byte) error {
	// nonce, ciphertext, err := EncryptXChaCha20Poly1305(p.hash, msg)
	// w.Write()
	return nil
}

func (p *Passphrase) Decrypt(ctx context.Context, r io.Reader) ([]byte, error) {
	// TODO: improve this
	ciphertext, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	return DecryptXChaChaPoly1305(p.pwhash, p.nonce, ciphertext)
}

func Argon2Params() KDF {
	return KDF{
		Memory:  64 * 1024,
		Threads: 2,
		Time:    3,
		SaltLen: 16,
		KeyLen:  32,
	}
}

func GeneratePasswordHash(pw []byte, p *KDF) (hash, salt []byte, err error) {
	salt, err = GenerateKey(int(p.SaltLen))
	if err != nil {
		return nil, nil, err
	}
	return argon2.IDKey(pw, salt, p.Time, p.Memory, p.Threads, p.KeyLen), salt, nil
}

func GenerateEncodedPasswordHash(pw []byte, p *KDF) (string, error) {
	hash, salt, err := GeneratePasswordHash(pw, p)
	if err != nil {
		return "", err
	}

	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Hash := base64.RawStdEncoding.EncodeToString(hash)

	encodedHash := fmt.Sprintf("%s$v=%d$m=%d,t=%d,p=%d$%s$%s", PassphraseHashPrefix, argon2.Version, p.Memory, p.Time, p.Threads, b64Salt, b64Hash)

	return encodedHash, nil
}

func DecodeArgon2IDHash(encodedHash string) (kdf *KDF, salt []byte, hash []byte, err error) {
	kv := strings.Split(encodedHash, "$")
	if len(kv) != 6 {
		return nil, nil, nil, ErrInvalidFormat
	}

	// future compatibility - older records cannot be decrypted with new versions, so we need to check and notify
	var version int
	_, err = fmt.Sscanf(kv[2], "v=%d", &version)
	if err != nil {
		return nil, nil, nil, err
	}
	if version != argon2.Version {
		return nil, nil, nil, ErrIncompatibleVersion
	}

	kdf = new(KDF)

	_, err = fmt.Sscanf(kv[3], "m=%d,t=%d,p=%d", &kdf.Memory, &kdf.Time, &kdf.Threads)
	if err != nil {
		return nil, nil, nil, err
	}

	salt, err = base64.RawStdEncoding.DecodeString(kv[4])
	if err != nil {
		return nil, nil, nil, err
	}
	kdf.SaltLen = uint32(len(salt))

	hash, err = base64.RawStdEncoding.DecodeString(kv[5])
	if err != nil {
		return nil, nil, nil, err
	}
	kdf.KeyLen = uint32(len(hash))

	return kdf, salt, hash, nil
}
