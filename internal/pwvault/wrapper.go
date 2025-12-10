package pwvault

import (
	"context"
	"io"
)

type encryptor interface {
	Encrypt(ctx context.Context, w io.Writer, msg []byte) error
	Decrypt(ctx context.Context, r io.Reader) ([]byte, error)
}
