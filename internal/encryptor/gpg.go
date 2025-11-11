package encryptor

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"strings"
)

type gpg struct {
	recipients []string
	armor      bool
}

func newGPGEncryptor(recipients []string) Encryptor {
	return &gpg{
		recipients: recipients,
	}
}

func (r *gpg) Encrypt(name string, msg []byte) error {
	if !strings.HasSuffix(name, ".gpg") {
		return errors.New("name does not have '.gpg' suffix")
	}

	args := []string{"--encrypt", "--armor", "--output", name}
	for _, recipient := range r.recipients {
		args = append(args, "--recipient", recipient)
	}

	// if file with name already exists, then gpg will ask user to overwrite it (this message is being caputred by stderr)
	cmd := exec.Command("gpg", args...)
	cmd.Stdin = bytes.NewReader(msg)

	_, err := cmd.CombinedOutput()
	if err != nil {
		return err
	}

	return nil
}

func (r *gpg) Decrypt(name string) ([]byte, error) {
	cmd := exec.Command("gpg", "--quiet", "--decrypt", name)
	// GPG uses pinentry prompt for the passphrase dialog. Since fd are set to nil by exec command, gpg does not have tty to talk to, so we set
	cmd.Stdin = os.Stdin

	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, err
	}

	return bytes.TrimSpace(out), nil
}
