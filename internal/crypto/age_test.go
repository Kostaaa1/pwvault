package crypto

import (
	"bytes"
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

func gneerateKeys(t *testing.T) data {
	tmp := string(filepath.Separator) + filepath.Join("tmp", "keytest.txt")
	cmd := exec.Command("age-keygen", "-o", tmp)

	var errBuf bytes.Buffer
	cmd.Stderr = &errBuf

	err := cmd.Run()
	require.NoError(t, err)

	public := strings.TrimSpace(errBuf.String())
	r := strings.TrimPrefix(public, "Public key: ")

	return data{
		recipient: r,
		keyFile:   tmp,
	}
}

func TestEncryption_Age(t *testing.T) {
	t.Parallel()

	keys := gneerateKeys(t)
	defer func() {
		err := os.Remove(keys.keyFile)
		require.NoError(t, err)
	}()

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
}
