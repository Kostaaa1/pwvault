package storage

import (
	"encoding/json"
	"io"

	"gopkg.in/yaml.v3"
)

type codecType int

const (
	CodecYAML codecType = iota
	CodecJSON
	CodecBinary
)

type codecInterface interface {
	Encode(w io.Writer, v interface{}) error
	Decode(r io.Reader, v interface{}) error
	FileExt() string
}

type yamlCodec struct{}

func (c *yamlCodec) Encode(w io.Writer, v interface{}) error {
	return yaml.NewEncoder(w).Encode(v)
}
func (c *yamlCodec) Decode(r io.Reader, v interface{}) error {
	return yaml.NewDecoder(r).Decode(v)
}
func (c *yamlCodec) FileExt() string { return ".yaml" }

type jsonCodec struct{}

func (c *jsonCodec) Encode(w io.Writer, v interface{}) error {
	return json.NewEncoder(w).Encode(v)
}
func (c *jsonCodec) Decode(r io.Reader, v interface{}) error {
	return json.NewDecoder(r).Decode(v)
}
func (c *jsonCodec) FileExt() string { return ".json" }

type binaryCodec struct{}

func (c *binaryCodec) Encode(w io.Writer, v interface{}) error {
	return nil
}
func (c *binaryCodec) Decode(r io.Reader, v interface{}) error {
	return nil
}
func (c *binaryCodec) FileExt() string { return ".bin" }
