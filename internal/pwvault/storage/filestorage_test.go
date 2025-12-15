package storage

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Kostaaa1/pass/internal/fs"
	"github.com/Kostaaa1/pass/internal/pwvault"
	"github.com/Kostaaa1/pass/internal/pwvault/crypto"
	"github.com/stretchr/testify/require"
)

func randomConfig() *pwvault.Config {
	return &pwvault.Config{
		DefaultRecipients: []string{
			crypto.GenRandomAgeRecipient(),
			crypto.GenRandomGPGFingerprint(),
			crypto.GenRandomArgon2IDEncodedHash(),
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

func createTestConfig(t *testing.T, fs *fileStorage, dir string) {
	f, err := os.Create(filepath.Join(dir, ".config"+fs.codec.FileExt()))
	t.Cleanup(func() {
		t.Log("cleaning up temp file: ", f.Name())
		os.Remove(f.Name())
	})
	require.NoError(t, err)
	require.NotNil(t, f)
	require.NoError(t, fs.codec.Encode(f, randomConfig()))
	require.NoError(t, f.Close())
}

func TestEffectiveRecipients_FileStorage(t *testing.T) {
	t.Parallel()

	storage, err := NewFileStorage(CodecJSON)
	require.NoError(t, err)

	t.Run("failed to find parent recipients", func(t *testing.T) {
		recipients, err := storage.EffectiveRecipients("/some/random/path")
		require.NoError(t, err)
		require.Empty(t, recipients)
	})

	t.Run("inherit parent recipients", func(t *testing.T) {
		root, err := fs.RootPath()
		require.NoError(t, err)

		testDir1 := filepath.Join(root, "dir1")
		testDir2 := filepath.Join(root, "dir1", "dir2")
		testDir3 := filepath.Join(root, "dir1", "dir2", "dir3")

		err = os.MkdirAll(testDir3, 0700)
		require.NoError(t, err)

		t.Cleanup(func() {
			t.Log("Cleaning up temp dirs...", testDir1)
			require.NoError(t, os.Remove(testDir3))
			require.NoError(t, os.Remove(testDir2))
			require.NoError(t, os.Remove(testDir1))
		})

		createTestConfig(t, storage, root)
		createTestConfig(t, storage, testDir1)
		createTestConfig(t, storage, testDir2)
		createTestConfig(t, storage, testDir3)

		name := filepath.Join("dir1", "dir2", "dir3", "EntryName")

		recipients, err := storage.EffectiveRecipients(name)
		t.Log(len(recipients))

		require.NoError(t, err)
		require.Equal(t, len(recipients), 12)
	})
}
