package crypto

import (
	"bytes"
	"io"
	"os"
	"os/exec"
)

type Age struct{}

func (a *Age) Encrypt(w io.Writer, recipients []string, payload []byte, opts EncryptOpts) error {
	// age [--encrypt] (-r RECIPIENT | -R PATH)... [--armor] [-o OUTPUT] [INPUT]
	// age [--encrypt] --passphrase [--armor] [-o OUTPUT] [INPUT]

	args := []string{"--encrypt"}

	if len(recipients) > 0 {
		for _, rec := range recipients {
			args = append(args, "-r", rec)
		}
	} else {
		args = append(args, "--passphrase")
	}

	if opts.Armor {
		args = append(args, "--armor")
	}

	args = append(args, "-o", "-")

	cmd := exec.Command("age", args...)
	// cmd.Stdin = bytes.NewBuffer(payload)
	// cmd.Stdout = w
	// cmd.Stderr = os.Stderr

	cmd.Stdin = nil
	cmd.Stdout = nil
	cmd.Stderr = nil

	if err := cmd.Run(); err != nil {
		return err
	}

	return nil
}

func (a *Age) Decrypt(r io.Reader, keyFile string) ([]byte, error) {
	// age --decrypt [-i PATH]... [-o OUTPUT] [INPUT]
	cmd := exec.Command("age", "--decrypt", "-i", keyFile, "-o", "-")

	cmd.Stdin = r
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return nil, err
	}

	return bytes.TrimSpace(out.Bytes()), nil
}
