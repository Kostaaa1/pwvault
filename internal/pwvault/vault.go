package pwvault

import (
	"bytes"
	"context"
	"fmt"
	"os"

	"github.com/Kostaaa1/pass/internal/pwvault/crypto"
	"golang.org/x/crypto/chacha20poly1305"
)

type StorageRepository interface {
	Insert(entry *SealedEntry, name string) error
	Get(name string) (*SealedEntry, error)
	ParentRecipients(name string) ([]string, error)
}

type vault struct {
	storage StorageRepository
}

func New(storage StorageRepository) *vault {
	return &vault{
		storage: storage,
	}
}

// TODO: zero-out nonce, key, ciphertext etc.
func (v *vault) Insert(
	name string,
	plaintext []byte,
	recipients []string,
	onExist func(name string) bool,
) error {
	// check if entry with name already exists
	oldEntry, err := v.storage.Get(name)
	if err != nil && !os.IsNotExist(err) {
		fmt.Println(err)
		return err
	}

	// if it does exist, call onExist callback - asks users to overwrite it
	if oldEntry != nil && onExist != nil && !onExist(name) {
		return nil
	}

	// generate data encryption key
	dek, err := crypto.GenerateKey(chacha20poly1305.KeySize)
	if err != nil {
		return err
	}

	// use it to encrypt the plaintext
	nonce, ciphertext, err := crypto.EncryptXChaCha20Poly1305(dek, plaintext)
	if err != nil {
		return err
	}

	// aggregate recipients entry.
	parent, err := v.storage.ParentRecipients(name)
	if err != nil {
		return err
	}
	recipients = append(recipients, parent...)

	// create new entry
	entry, err := newEntry(oldEntry, nonce, ciphertext, recipients)
	if err != nil {
		return err
	}

	// wrap it - encrypt the dek for all recipients
	if err := entry.WrapAll(dek[:]); err != nil {
		return err
	}

	// storage insert
	return v.storage.Insert(entry, name)
}

func (v *vault) Get(name string) ([]byte, error) {
	entry, err := v.storage.Get(name)
	if err != nil {
		return nil, err
	}

	// TODO: how to detect the wrapper that user should be using using?
	wrapper := entry.WrappedKey[typeGPG]
	enc := typeGPG.encryptor(wrapper.Recipients)
	buf := bytes.NewBuffer(wrapper.CipherKey)
	key, err := enc.Decrypt(context.Background(), buf)
	if err != nil {
		return nil, err
	}

	return crypto.DecryptXChaChaPoly1305(key, entry.Nonce, entry.CipherText)
}
