package pwvault

import (
	"bytes"
	"context"
	"errors"
	"sync"
	"time"
)

type Config struct {
	DefaultRecipients []string `json:"recipients"`
	// Support notification
	// PasswordPolicy
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type WrappedKey struct {
	CipherKey  []byte   `json:"cipher_key"`
	Recipients []string `json:"recipients"`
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

func newEntry(
	version uint64,
	nonce,
	ciphertext []byte,
	recipients []string,
) (*SealedEntry, error) {
	entry := &SealedEntry{
		Version:    version,
		Nonce:      nonce,
		CipherText: ciphertext,
		WrappedKey: make(map[backendType]WrappedKey),
	}

	if err := entry.AddRecipients(recipients); err != nil {
		return nil, err
	}

	if len(entry.WrappedKey) == 0 {
		return nil, errors.New("wrappers are empty")
	}

	return entry, nil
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

func (e *SealedEntry) addRec(t backendType, rec string) {
	w := e.WrappedKey[t]
	w.Recipients = append(w.Recipients, rec)
	e.WrappedKey[t] = w
}

// TODO: shit function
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
