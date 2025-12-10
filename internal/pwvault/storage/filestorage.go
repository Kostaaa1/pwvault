package storage

import (
	"io"
	"os"
	"path/filepath"

	"github.com/Kostaaa1/pass/internal/fs"
	"github.com/Kostaaa1/pass/internal/pwvault"
	"gopkg.in/yaml.v3"
)

type Codec interface {
	Encode(w io.Writer, v interface{}) error
	Decode(r io.Reader, v interface{}) error
	FileExt() string
}

type YAMLCodec struct{}

func (c *YAMLCodec) Encode(w io.Writer, v interface{}) error { return yaml.NewEncoder(w).Encode(v) }
func (c *YAMLCodec) Decode(r io.Reader, v interface{}) error { return yaml.NewDecoder(r).Decode(v) }
func (c *YAMLCodec) FileExt() string                         { return ".yaml" }

type fileStorage struct {
	root  string
	codec Codec
	// how will serializer be detected? should i have global config?
	// serializer - serialize Entry
}

func NewFileStorage(codec Codec) (*fileStorage, error) {
	root, err := fs.RootPath()
	if err != nil {
		return nil, err
	}
	return &fileStorage{root, codec}, nil
}

func (s *fileStorage) buildEntryPath(name string, ext string) string {
	return filepath.Join(s.root, name+ext)
}

func (fs *fileStorage) Insert(e *pwvault.Entry) (err error) {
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

func (fs *fileStorage) Get(name string) (*pwvault.Entry, error) {
	fullpath := fs.buildEntryPath(name, fs.codec.FileExt())

	f, err := os.Open(fullpath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	entry := new(pwvault.Entry)

	if err := fs.codec.Decode(f, &entry); err != nil {
		return nil, err
	}

	return entry, nil
}
