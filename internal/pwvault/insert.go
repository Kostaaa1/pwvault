package pwvault

import (
	"errors"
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
func (v *Vault) Insert(
	name string,
	plaintext []byte,
	recipients []string,
	pwHash string,
) error {
	oldEntry, err := v.Storage.Get(name)
	if err != nil && !os.IsNotExist(err) {
		return err
	}

	if oldEntry != nil && v.OnExist(name) {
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
	return v.Storage.Insert(entry)
}

// create new entry, user oldEntry wrappers if provided, otherwise use recipients and pwHash to build the Wrappers. Errors are being returned if entry has 0 Wrappers, or if recipient couldn't be discovered by entry.AddRecipients()
func newEntry(
	oldEntry *Entry,
	name string,
	nonce,
	ciphertext []byte,
	recipients []string,
	pwHash string,
) (*Entry, error) {
	version := uint64(1)
	if oldEntry != nil {
		version = oldEntry.Version + 1
	}

	entry := &Entry{
		Version:    version,
		Name:       name,
		Nonce:      nonce,
		CipherText: ciphertext,
		Wrappers:   make(map[backendType]Wrapper),
	}

	if oldEntry != nil && len(recipients) == 0 {
		entry.SetWrappers(oldEntry.Wrappers)
	} else {
		if err := entry.AddRecipients(recipients, pwHash); err != nil {
			return nil, err
		}
	}

	if len(entry.Wrappers) == 0 {
		return nil, errors.New("wrappers are empty - ")
	}

	return entry, nil
}

func (v *Vault) Read(name string) {
	// get entry data
	// v.storage.Get()
}
