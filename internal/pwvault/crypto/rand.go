package crypto

import (
	"crypto/rand"
	"encoding/base32"
	"encoding/hex"
	"strings"
)

// generate random public keys for supported encryptors

func GenRandomAgeRecipient() string {
	src := make([]byte, 32)
	if _, err := rand.Read(src); err != nil {
		panic(err)
	}
	enc := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(src)
	return "age1" + strings.ToLower(enc)
}

func GenRandomGPGFingerprint() string {
	src := make([]byte, 20)
	if _, err := rand.Read(src); err != nil {
		panic(err)
	}
	return strings.ToUpper(hex.EncodeToString(src))
}

func GenRandomArgon2IDEncodedHash() string {
	p := Argon2Params()

	pw, err := GenerateKey(16)
	if err != nil {
		panic(err)
	}

	enc, err := GenerateEncodedPasswordHash(pw, &p)
	if err != nil {
		panic(err)
	}

	return enc
}
