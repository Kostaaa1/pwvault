package crypto

import (
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
)

type Age struct {
	recipients []string
	armor      bool
	keyfile    string
}

func NewAgeEncryptor(keyfile string, recipients []string, armor bool) *Age {
	return &Age{recipients, armor, keyfile}
}

func (a *Age) Encrypt(ctx context.Context, w io.Writer, msg []byte) error {
	// age [--encrypt] (-r RECIPIENT | -R PATH)... [--armor] [-o OUTPUT] [INPUT]
	// age [--encrypt] --passphrase [--armor] [-o OUTPUT] [INPUT]
	args := []string{"--encrypt"}

	if len(a.recipients) > 0 {
		for _, rec := range a.recipients {
			args = append(args, "-r", rec)
		}
	} else {
		args = append(args, "--passphrase")
	}

	if a.armor {
		args = append(args, "--armor")
	}

	args = append(args, "-o", "-")

	cmd := exec.CommandContext(ctx, "age", args...)
	cmd.Stdin = bytes.NewBuffer(msg)
	cmd.Stdout = w
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return err
	}

	return nil
}

func (a *Age) Decrypt(ctx context.Context, r io.Reader) ([]byte, error) {
	// age --decrypt [-i PATH]... [-o OUTPUT] [INPUT]
	cmd := exec.CommandContext(ctx, "age", "--decrypt", "-i", a.keyfile, "-o", "-")

	cmd.Stdin = r
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return nil, err
	}

	return bytes.TrimSpace(out.Bytes()), nil
}
