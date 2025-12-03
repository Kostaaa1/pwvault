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

type KDF struct {
	Memory  uint32 `yaml:"memory"`
	Time    uint32 `yaml:"iterations"`
	Threads uint8  `yaml:"threads"`
	SaltLen uint32 `yaml:"salt_length"`
	KeyLen  uint32 `yaml:"key_length"`
}

var (
	ErrInvalidFormat       = errors.New("encoded hash is not in the correct format")
	ErrIncompatibleVersion = errors.New("incompatible version of argon2")
)

// hardcoded params for argon2id taken from OWASP
func Argon2Params() KDF {
	return KDF{
		Memory:  64 * 1024,
		Threads: 2,
		Time:    3,
		SaltLen: 16,
		KeyLen:  32,
	}
}

func GeneratePasswordHash(pw []byte, p *KDF) (string, error) {
	salt, err := GenerateKey(int(p.SaltLen))
	if err != nil {
		return "", err
	}

	hash := argon2.IDKey(pw, salt, p.Time, p.Memory, p.Threads, p.KeyLen)

	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Hash := base64.RawStdEncoding.EncodeToString(hash)

	encodedHash := fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version, p.Memory, p.Time, p.Threads, b64Salt, b64Hash)

	kdf, salt, hash, err := DecodeArgon2IDHash(encodedHash)
	if err != nil {
		return "", err
	}
	fmt.Println(hash)
	fmt.Println(salt)
	fmt.Println(kdf)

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

type passphrase struct{}

func (pp *passphrase) Encrypt(ctx context.Context, w io.Writer, msg []byte) error {
	return nil
}

func (p *passphrase) Decrypt(ctx context.Context, r io.Reader) ([]byte, error) {
	return nil, nil
}
