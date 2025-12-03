package fs

import (
	"os"
	"path/filepath"
	"sync"
)

// atomically write files in batches. if one temp file write fails, all fails.
type batch struct {
	mu          sync.Mutex
	tempFiles   map[string]string
	writeFailed bool
}

func NewAtomicWriter() *batch {
	return &batch{}
}

func (b *batch) Commit() error {
	return nil
}

func (b *batch) rollback() error {
	// close and removae all temp files
	// clear map
	return nil
}

func (b *batch) CreateTempFile(filename string, data []byte, perm os.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(filename), filepath.Base(filename)+".tmp")
	if err != nil {
		return err
	}

	// name := tmp.Name()
	// defer os.Remove(name)
	// defer tmp.Close()

	if _, err := tmp.Write(data); err != nil {
		return err
	}
	if err := tmp.Chmod(perm); err != nil {
		return err
	}
	if err = tmp.Sync(); err != nil {
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}

	// if err = os.Rename(tmp.Name(), filename); err != nil {
	// 	return err
	// }

	return nil
}
