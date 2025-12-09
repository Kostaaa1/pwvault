package pwvault

import (
	"github.com/Kostaaa1/pass/internal/crypto"
)

func (v *Vault) Insert(name string, data []byte, recipients []string) error {
	// get the entry/check if it exists.
	// if found the entry
	// 	- ask to overwrite (OnExist)
	//  - use its version, use its wrappers if recipients param is emptry slice of strings
	//  - if not wrappers, abort and return error
	// then
	// 	- get AEAD (symmetric) key, and use it to encrypt the data param - retrieve cipher text
	// 	- use wrappers to encrypt the key, overwrite the entry
	//  - cipher text needs to be serialized - use either MessagePack/CBOR/or custom binary file format
	//  - use storage from pwvault, and insert the entry
	// - zero-out nonce, key, ciphertext etc.

	key, err := crypto.GenerateXChaChaKey()
	if err != nil {
		return err
	}

	nonce, ciphertext, err := crypto.EncryptXChaCha20Poly1305(key, data)
	if err != nil {
		return err
	}

	metadata, err := buildMetadata()
	if err != nil {
		return err
	}

	// either use
	// TODO: populate wrappers - they come from:
	// flag arguments
	// already existing entry
	// or global metadata

	// serialize the struct - MessagePack/CBOR

	// store entry in storage

	return nil
}

// refactor
func buildMetadata(
	entry *crypto.Entry,
	recipients []string,
	nonce []byte,
	ciphertext []byte,
	key []byte,
	name string,
	passphraseHash string,
) (md *crypto.Entry, err error) {
	metadata := &crypto.Entry{
		Version:    1,
		Nonce:      nonce,
		CipherText: ciphertext,
	}

	if entry != nil {
		metadata.SetWrappers(entry.Wrappers)
	}

	for _, rec := range recipients {
		t, err := crypto.DiscoverBackendType(&rec)
		if err != nil {
			return nil, err
		}
		metadata.AddRecipient(t, rec)
	}

	if len(passphraseHash) > 0 {
		metadata.AddRecipient("passphrase", passphraseHash)
	}

	if err := metadata.WrapAll(key); err != nil {
		return nil, err
	}

	return metadata, nil
}
