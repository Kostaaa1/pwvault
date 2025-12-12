package storage

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Kostaaa1/pass/internal/fs"
	"github.com/Kostaaa1/pass/internal/pwvault"
)

type fileStorage struct {
	root  string
	codec codecInterface
	// how will serializer be detected? should i have global config?
}

func NewFileStorage(ct codecType) (*fileStorage, error) {
	root, err := fs.RootPath()
	if err != nil {
		return nil, err
	}

	var codec codecInterface

	switch ct {
	case CodecJSON:
		codec = new(jsonCodec)
	case CodecYAML:
		codec = new(yamlCodec)
	case CodecBinary:
	default:
		return nil, errors.New("invalid codec type")
	}

	return &fileStorage{root, codec}, nil
}

func (s *fileStorage) buildEntryPath(name string, ext string) string {
	return filepath.Join(s.root, name+ext)
}

func (fs *fileStorage) Insert(e *pwvault.SealedEntry) (err error) {
	fullpath := fs.buildEntryPath(e.Name, fs.codec.FileExt())
	dir := filepath.Dir(fullpath)

	if _, err := os.Stat(dir); err != nil && os.IsNotExist(err) {
		if err := os.MkdirAll(dir, 0700); err != nil {
			return err
		}
	}

	f, err := os.OpenFile(fullpath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}

	defer func() {
		f.Close()
		if err != nil {
			os.Remove(f.Name())
		}
	}()

	return fs.codec.Encode(f, e)
}

func (fs *fileStorage) Get(name string) (*pwvault.SealedEntry, error) {
	fullpath := fs.buildEntryPath(name, fs.codec.FileExt())
	fmt.Println(fullpath)

	f, err := os.Open(fullpath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	entry := new(pwvault.SealedEntry)

	if err := fs.codec.Decode(f, &entry); err != nil {
		return nil, err
	}

	return entry, nil
}
