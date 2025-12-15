package storage

// func TestParentRecipients(t *testing.T) {
// 	t.Parallel()

// 	s, err := NewFileStorage(CodecJSON)
// 	require.NoError(t, err)

// 	recipients, err := s.ParentRecipients("/some/random/path")
// 	require.NoError(t, err)
// 	require.Empty(t, recipients)

// 	root, err := fs.RootPath()
// 	require.NoError(t, err)

// 	testDir := filepath.Join(root, "dir1", "dir2", "dir3", "dir4")

// 	err = os.MkdirAll(testDir, 0700)
// 	require.NoError(t, err)

// 	f, err := os.CreateTemp(testDir, ".config")
// 	t.Cleanup(func() {
// 		os.Remove()
// 	})

// 	require.NoError(t, err)
// }
