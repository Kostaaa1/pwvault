package crypto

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
	Name       string                  `yaml:"name"`
	Version    uint64                  `yaml:"version"`
	Nonce      []byte                  `yaml:"nonce"`
	CipherText []byte                  `yaml:"cipher_text"`
	Wrappers   map[backendType]Wrapper `yaml:"wrappers"`
}

func (m *Entry) SetWrappers(w map[backendType]Wrapper) {
	m.Wrappers = w
}

// Recipient will be recognized as pass if recipient is nil or empty string
// Age recipients starts with age prefix
// GPG keys are h
func (m *Entry) AddRecipient(t backendType, rec string) {
	w := m.Wrappers[t]
	w.Recipients = append(w.Recipients, rec)
	m.Wrappers[t] = w
}

func (m *Entry) encryptEntryKey(ctx context.Context, t backendType, dek []byte) error {
	w := m.Wrappers[t]
	enc := t.dekEncryptor(w.Recipients)

	var buf bytes.Buffer
	if err := enc.Encrypt(ctx, &buf, dek); err != nil {
		return err
	}

	w.CipherKey = buf.Bytes()
	m.Wrappers[t] = w
	return nil
}

func (m *Entry) WrapAll(dek []byte) error {
	if len(m.Wrappers) == 0 {
		return errors.New("no wrappers configured in m.Metadata")
	}

	// Data race?
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var wg sync.WaitGroup
	errCh := make(chan error, 1)

	// TODO: collect all errors
	for t := range m.Wrappers {
		t := t

		wg.Add(1)
		go func(t backendType) {
			defer wg.Done()

			select {
			case <-ctx.Done():
				return
			default:
			}

			if err := m.encryptEntryKey(ctx, t, dek); err != nil {
				select {
				case errCh <- err:
					cancel()
				default:
				}
			}
		}(t)
	}

	wg.Wait()
	close(errCh)

	if err, ok := <-errCh; ok {
		return err
	}

	return nil
}
