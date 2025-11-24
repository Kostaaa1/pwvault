package crypto

import (
	"bytes"
	"os"
	"os/exec"
)

type gpg struct{}

// recipients []string

// func NewGPG(recipients []string) crypto {
// 	return &gpg{recipients: recipients}
// }

func (r *gpg) Encrypt(dstPath string, recipients []string, payload []byte, params EncryptOpts) error {
	args := []string{"--encrypt", "--quiet", "--output", dstPath}

	if params.Armor {
		args = append(args, "--armor")
	}

	if params.Force {
		args = append(args, "--yes")
	}

	for _, rec := range recipients {
		args = append(args, "--recipient", rec)
	}

	cmd := exec.Command("gpg", args...)
	cmd.Stdin = bytes.NewReader(payload)
	cmd.Stderr = os.Stderr
	cmd.Stdout = os.Stdout

	if err := cmd.Run(); err != nil {
		return err
	}

	return nil
}

func (e *gpg) Decrypt(path string) ([]byte, error) {
	cmd := exec.Command("gpg", "--quiet", "--decrypt", path)

	cmd.Stdin = os.Stdin
	out := new(bytes.Buffer)
	cmd.Stdout = out
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return nil, err
	}

	return bytes.TrimSpace(out.Bytes()), nil
}
