package pwvault

import (
	"bytes"
	"context"
	"fmt"
	"os"

	"github.com/Kostaaa1/pass/internal/pwvault/crypto"
)

// get the entry/check if it exists.
// if found the entry
//   - ask to overwrite (OnExist)
//   - use its version, use its wrappers if recipients param is emptry slice of strings
//   - if not wrappers, abort and return error
//
// then
//   - get AEAD (symmetric) key, and use it to encrypt the data param - retrieve cipher text
//   - use wrappers to encrypt the key, overwrite the entry
//   - cipher text needs to be serialized - use either MessagePack/CBOR/or custom binary file format
//   - use storage from pwvault, and insert the entry
//   - TODO: zero-out nonce, key, ciphertext etc.
func (v *vault) Insert(
	name string,
	plaintext []byte,
	recipients []string,
	pwHash string,
	onExist func(name string) bool,
) error {
	oldEntry, err := v.storage.Get(name)
	if err != nil && !os.IsNotExist(err) {
		fmt.Println(err)
		return err
	}

	if oldEntry != nil && !onExist(name) {
		return nil
	}

	dek, err := crypto.GenerateXChaChaKey()
	if err != nil {
		return err
	}

	nonce, ciphertext, err := crypto.EncryptXChaCha20Poly1305(dek, plaintext)
	if err != nil {
		return err
	}

	entry, err := newEntry(oldEntry, name, nonce, ciphertext, recipients, pwHash)
	if err != nil {
		return err
	}

	if err := entry.WrapAll(dek[:]); err != nil {
		return err
	}

	// store entry in storage
	return v.storage.Insert(entry)
}

func (v *vault) Get(name string) ([]byte, error) {
	entry, err := v.storage.Get(name)
	if err != nil {
		return nil, err
	}

	// TODO: how to detect the wrapper that user should be using using?
	typ := typeGPG
	wrapper := entry.Wrappers[typ]
	enc := typeGPG.encryptor(wrapper.Recipients)
	buf := bytes.NewBuffer(wrapper.CipherKey)
	key, err := enc.Decrypt(context.Background(), buf)
	if err != nil {
		return nil, err
	}

	return crypto.DecryptXChaChaPoly1305(key, entry.Nonce, entry.CipherText)
}
