package crypto

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"sync"
)

type wrapper struct {
	// cipher that can be read by recipients
	CipherKey string `json:"cipher_key" yaml:"cipher_key"`
	// asymmetric public keys or encoded argon2id kdf params with salt
	Recipients []string `json:"recipients" yaml:"recipients"`
}

type Metadata struct {
	Version uint64 `json:"version" yaml:"version"`
	// DEK nonce - decryption
	Nonce string `json:"nonce" yaml:"nonce"`
	// crypto algorithm that is being used for encrypting the DEK
	Cipher string `json:"cipher" yaml:"cipher"`
	// location of the ciphertext
	CipherTextPath string `json:"cipher_text_path" yaml:"cipher_text_path"`
	// wrappers that can encrypt/decrypt thekey
	Wrappers map[backendType]wrapper `json:"wrappers" yaml:"wrappers"`
}

func NewMetadata(nonce []byte, cipherTextPath string) *Metadata {
	return &Metadata{
		Version:        1,
		Nonce:          base64.RawStdEncoding.Strict().EncodeToString(nonce),
		Cipher:         "poly305",
		CipherTextPath: cipherTextPath,
		Wrappers:       map[backendType]wrapper{},
	}
}

func (m *Metadata) SetWrappers(w map[backendType]wrapper) {
	m.Wrappers = w
}

// Recipient will be recognized as pass if recipient is nil or empty string
// Age recipients starts with age prefix
// GPG keys are h
func (m *Metadata) AddRecipient(t backendType, rec string) {
	w := m.Wrappers[t]
	w.Recipients = append(w.Recipients, rec)
	m.Wrappers[t] = w
}

func (m *Metadata) work(ctx context.Context, t backendType, dek []byte) error {
	w := m.Wrappers[t]
	enc := t.dekEncryptor(w.Recipients)

	var buf bytes.Buffer
	if err := enc.Encrypt(ctx, &buf, dek); err != nil {
		return err
	}

	w.CipherKey = buf.String()
	m.Wrappers[t] = w
	return nil
}

func (m *Metadata) WrapAll(dek []byte) error {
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

			if err := m.work(ctx, t, dek); err != nil {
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
