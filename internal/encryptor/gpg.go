package encryptor

import (
	"fmt"
	"os/exec"
	"strings"
)

type gpg struct {
	name       string
	recipients []string
}

func newGPGEncryptor(name string, recipients []string) Encryptor {
	if !strings.HasSuffix(name, ".gpg") {
		name += ".gpg"
	}
	return &gpg{name, recipients}
}

func (r *gpg) Encrypt(msg string) error {
	args := []string{"--encrypt", "--armor", "--output", r.name}
	for _, recipient := range r.recipients {
		args = append(args, "--recipient", recipient)
	}

	cmd := exec.Command("gpg", args...)

	cmd.Stdin = strings.NewReader(msg)

	_, err := cmd.CombinedOutput()
	if err != nil {
		return err
	}

	return nil
}

func (r *gpg) Decrypt(filename string) error {
	args := []string{"--decrypt", filename}
	cmd := exec.Command("gpg", args...)

	out, err := cmd.CombinedOutput()
	if err != nil {
		return err
	}
	fmt.Println(out)

	return nil
}
