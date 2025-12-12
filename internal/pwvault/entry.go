package pwvault

import (
	"bytes"
	"context"
	"errors"
	"time"
)

// type Wrapper struct {
// 	CipherKey []byte `json:"cipher_key"`
// 	// recipient can be: age/gpg or argon2id encoded hash
// 	Recipients []string `json:"recipients"`
// }

// type Entry struct {
// 	mu         sync.RWMutex
// 	Name       string                  `json:"name"`
// 	Version    uint64                  `json:"version"`
// 	Nonce      []byte                  `json:"nonce"`
// 	CipherText []byte                  `json:"cipher_text"`
// 	Wrappers   map[backendType]Wrapper `json:"wrappers"`
// }

type WrappedKey struct {
	CipherKey  []byte   `json:"cipher_key"`
	Recipients []string `json:"recipients"`
}

type DirectoryLevel struct {
	Recipients []string  `json:"recipients"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type SealedEntry struct {
	Version    uint64                     `json:"version"`
	Name       string                     `json:"name"`
	Nonce      []byte                     `json:"nonce"`
	CipherText []byte                     `json:"cipher_text"`
	WrappedKey map[backendType]WrappedKey `json:"wrapped_key"`
	CreatedAt  time.Time                  `json:"created_at"`
	UpdatedAt  time.Time                  `json:"updated_at"`
}

func (e *SealedEntry) SetWrappers(w map[backendType]WrappedKey) {
	e.WrappedKey = w
}

func (e *SealedEntry) AddRecipients(recs []string, pwHash string) error {
	for _, rec := range recs {
		t, err := discoverBackendType(rec)
		if err != nil {
			return err
		}
		e.addRec(t, rec)
	}

	if len(pwHash) > 0 {
		e.addRec("passphrase", pwHash)
	}

	return nil
}

// Recipient will be recognized as pass if recipient is nil or empty string
// Age recipients starts with age prefix
// GPG keys are h
func (e *SealedEntry) addRec(t backendType, rec string) {
	w := e.WrappedKey[t]
	w.Recipients = append(w.Recipients, rec)
	e.WrappedKey[t] = w
}

// TODO: Weak
func (e *SealedEntry) WrapAll(dek []byte) error {
	if len(e.WrappedKey) == 0 {
		return errors.New("no wrappers configured in e.Entry")
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for et := range e.WrappedKey {
		wrapper := e.WrappedKey[et]

		enc := et.encryptor(wrapper.Recipients)
		var buf bytes.Buffer
		if err := enc.Encrypt(ctx, &buf, dek); err != nil {
			return err
		}
		wrapper.CipherKey = buf.Bytes()

		e.WrappedKey[et] = wrapper
	}

	return nil
}

// TODO:
// create new entry, user oldEntry wrappers if provided, otherwise use recipients and pwHash to build the Wrappers. Errors are being returned if entry has 0 Wrappers, or if recipient couldn't be discovered by entry.AddRecipients()
func newEntry(
	oldEntry *SealedEntry,
	name string,
	nonce,
	ciphertext []byte,
	recipients []string,
	pwHash string,
) (*SealedEntry, error) {
	version := uint64(1)
	if oldEntry != nil {
		version = oldEntry.Version + 1
	}

	entry := &SealedEntry{
		Version:    version,
		Name:       name,
		Nonce:      nonce,
		CipherText: ciphertext,
		WrappedKey: make(map[backendType]WrappedKey),
	}

	if oldEntry != nil && len(recipients) == 0 {
		entry.SetWrappers(oldEntry.WrappedKey)
	} else {
		if err := entry.AddRecipients(recipients, pwHash); err != nil {
			return nil, err
		}
	}

	if len(entry.WrappedKey) == 0 {
		return nil, errors.New("wrappers are empty - ")
	}

	return entry, nil
}
