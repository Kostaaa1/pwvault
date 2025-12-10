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
