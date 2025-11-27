package crypto

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

type data struct {
	recipient string
	keyFile   string
}

func generateAgeKey(t *testing.T) data {
	t.Helper()

	tmpDir, err := os.MkdirTemp("", "agekey-*")
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.RemoveAll(tmpDir) })

	keyPath := filepath.Join(tmpDir, "key.txt")
	fmt.Println(keyPath)

	cmd := exec.Command("age-keygen", "-o", keyPath)

	var errBuf bytes.Buffer
	cmd.Stderr = &errBuf

	err = cmd.Run()
	require.NoError(t, err, "age-keygen failed: %s", errBuf.String())

	public := strings.TrimSpace(errBuf.String())
	r := strings.TrimPrefix(public, "Public key: ")

	return data{
		recipient: r,
		keyFile:   keyPath,
	}
}

func TestEncryption_Age(t *testing.T) {
	t.Parallel()

	t.Run("Pass: encryption using key file", func(t *testing.T) {
		keys := generateAgeKey(t)

		message := []byte("Hello, world")
		var buffer bytes.Buffer

		enc := age{}

		err := enc.Encrypt(&buffer, []string{keys.recipient}, message, EncryptOpts{})
		require.NoError(t, err)
		require.Greater(t, len(buffer.Bytes()), 0)

		decrypted, err := enc.Decrypt(&buffer, keys.keyFile)
		require.NoError(t, err)
		require.Equal(t, len(decrypted), len(message))
		require.True(t, bytes.Equal(message, decrypted))
	})

	t.Run("Pass: using passphrase", func(t *testing.T) {
		keys := generateAgeKey(t)

		message := []byte("Hello, world")
		var buffer bytes.Buffer

		enc := Age{}

		err := enc.Encrypt(&buffer, []string{keys.recipient}, message, EncryptOpts{})
		require.NoError(t, err)
		require.Greater(t, len(buffer.Bytes()), 0)

		decrypted, err := enc.Decrypt(&buffer, keys.keyFile)
		require.NoError(t, err)
		require.Equal(t, len(decrypted), len(message))
		require.True(t, bytes.Equal(message, decrypted))
	})
}
