package pwvault

import (
	"bytes"
	"context"
	"errors"
	"sync"
)

type Wrapper struct {
	CipherKey []byte `yaml:"cipher_key"`
	// recipient can be: age/gpg or argon2id encoded hash
	Recipients []string `yaml:"recipients"`
}

type Entry struct {
	Name       string `yaml:"name"`
	Version    uint64 `yaml:"version"`
	Nonce      []byte `yaml:"nonce"`
	CipherText []byte `yaml:"cipher_text"`
	mu         sync.RWMutex
	Wrappers   map[backendType]Wrapper `yaml:"wrappers"`
}

func (e *Entry) SetWrappers(w map[backendType]Wrapper) {
	e.Wrappers = w
}

func (e *Entry) AddRecipients(recs []string, pwHash string) error {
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
func (e *Entry) addRec(t backendType, rec string) {
	w := e.Wrappers[t]
	w.Recipients = append(w.Recipients, rec)
	e.Wrappers[t] = w
}

// TODO: Weak
func (e *Entry) WrapAll(dek []byte) error {
	if len(e.Wrappers) == 0 {
		return errors.New("no wrappers configured in e.Entry")
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for et := range e.Wrappers {
		wrapper := e.Wrappers[et]

		enc := et.encryptor(wrapper.Recipients)
		var buf bytes.Buffer
		if err := enc.Encrypt(ctx, &buf, dek); err != nil {
			return err
		}
		wrapper.CipherKey = buf.Bytes()

		e.Wrappers[et] = wrapper
	}

	return nil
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
