package pwvault

import (
	"bytes"
	"context"
	"errors"
	"sync"
	"time"
)

type WrappedKey struct {
	CipherKey  []byte   `json:"cipher_key"`
	Recipients []string `json:"recipients"`
}

type Config struct {
	DefaultRecipients []string  `json:"recipients"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type SealedEntry struct {
	Version    uint64                     `json:"version"`
	Nonce      []byte                     `json:"nonce"`
	CipherText []byte                     `json:"cipher_text"`
	WrappedKey map[backendType]WrappedKey `json:"wrapped_key"`
	CreatedAt  time.Time                  `json:"created_at"`
	UpdatedAt  time.Time                  `json:"updated_at"`
	mu         sync.Mutex
}

func (e *SealedEntry) SetWrappers(w map[backendType]WrappedKey) {
	e.WrappedKey = w
}

func (e *SealedEntry) AddRecipients(recs []string) error {
	for _, rec := range recs {
		t, err := discoverBackendType(rec)
		if err != nil {
			return err
		}
		e.addRec(t, rec)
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

// TODO: aggregate parent recipients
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
	nonce,
	ciphertext []byte,
	recipients []string,
) (*SealedEntry, error) {
	version := uint64(1)
	if oldEntry != nil {
		version = oldEntry.Version + 1
	}

	entry := &SealedEntry{
		Version:    version,
		Nonce:      nonce,
		CipherText: ciphertext,
		WrappedKey: make(map[backendType]WrappedKey),
	}

	if oldEntry != nil && len(recipients) == 0 {
		entry.SetWrappers(oldEntry.WrappedKey)
	} else {
		if err := entry.AddRecipients(recipients); err != nil {
			return nil, err
		}
	}

	if len(entry.WrappedKey) == 0 {
		return nil, errors.New("wrappers are empty")
	}

	return entry, nil
}
