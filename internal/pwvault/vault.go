package pwvault

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/Kostaaa1/pass/internal/pwvault/crypto"
	"golang.org/x/crypto/chacha20poly1305"
)

type StorageRepository interface {
	Insert(entry *SealedEntry, name string) error
	Get(name string) (*SealedEntry, error)
	// aggregates hierarchy recipients
	EffectiveRecipients(name string) ([]string, error)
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
	aggr, err := v.storage.EffectiveRecipients(name)
	if err != nil {
		return err
	}
	recipients = append(recipients, aggr...)

	// create new entry
	entry, err := newEntry(0, nonce, ciphertext, recipients)
	if err != nil {
		return err
	}

	// use existing entry wrapped keys if no recipients are provided
	if oldEntry != nil && len(recipients) == 0 {
		entry.WrappedKey = oldEntry.WrappedKey
	}

	// wrap it - encrypt the dek for all recipients
	if err := entry.WrapAll(dek[:]); err != nil {
		return err
	}

	b, err := json.MarshalIndent(entry, "", " ")
	if err != nil {
		panic(err)
	}
	fmt.Println(string(b))

	// storage insert
	// return v.storage.Insert(entry, name)
	return nil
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
