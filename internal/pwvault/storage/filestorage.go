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

func (fs *fileStorage) buildEntryPath(name string) string {
	return filepath.Join(fs.root, name+fs.codec.FileExt())
}

func (fs *fileStorage) Insert(e *pwvault.SealedEntry, name string) (err error) {
	fullpath := fs.buildEntryPath(name)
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

func (fs *fileStorage) ParentRecipients(name string) ([]string, error) {
	fullpath := fs.buildEntryPath(name)
	dir := filepath.Dir(fullpath)

	// go from entry up to root, and find parent recipients
	recipients := make([]string, 0)

	for {
		if dir == fs.root {
			break
		}

		f, err := os.Open(filepath.Join(dir, ".config"+fs.codec.FileExt()))
		if err == nil {
			defer f.Close()

			var config pwvault.Config
			if err := fs.codec.Decode(f, &config); err != nil {
				return nil, err
			}
			recipients = append(recipients, config.DefaultRecipients...)
			dir = filepath.Dir(dir)
		}

		if err != nil && !os.IsNotExist(err) {
			return nil, err
		}
	}

	return recipients, nil
}

func (fs *fileStorage) Get(name string) (*pwvault.SealedEntry, error) {
	fullpath := fs.buildEntryPath(name)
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
