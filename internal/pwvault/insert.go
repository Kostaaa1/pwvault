package pwvault

import (
	"github.com/Kostaaa1/pass/internal/crypto"
)

func (v *Vault) Insert(name string, data []byte, recipients []string) error {
	// get the entry/check if it exists.
	// if found the entry
	// 	- ask to overwrite (OnExist)
	//  - use its version, use wrappers if recipients param is emptry slice of strings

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

	// store cipher in storage

	return nil
}

// refactor
func buildMetadata(
	entry *crypto.Entry,
	recipients []string,
	nonce []byte,
	ciphertext []byte,
	dek []byte,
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

	if err := metadata.WrapAll(dek); err != nil {
		return nil, err
	}

	return metadata, nil
}
