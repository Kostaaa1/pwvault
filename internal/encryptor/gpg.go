package encryptor

import (
	"bytes"
	"os"
	"os/exec"
)

type gpg struct {
	recipients []string
}

func newGPGEncryptor(recipients []string) Encryptor {
	return &gpg{recipients: recipients}
}

func (r *gpg) Encrypt(dstPath string, msg []byte, params EncryptParams) error {
	args := []string{"--encrypt", "--quiet", "--output", dstPath}

	if params.Armor {
		args = append(args, "--armor")
	}

	if params.Force {
		args = append(args, "--yes")
	}

	for _, recipient := range r.recipients {
		args = append(args, "--recipient", recipient)
	}

	cmd := exec.Command("gpg", args...)
	cmd.Stdin = bytes.NewReader(msg)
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
