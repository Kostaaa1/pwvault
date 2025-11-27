package crypto

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"strings"
)

type GPG struct{}

// recipients []string

// func NewGPG(recipients []string) crypto {
// 	return &gpg{recipients: recipients}
// }

// robust gpg wrapper function that enctypts arbitrary bytes for specified recipients.
func (e *GPG) Encrypt(w io.Writer, recipients []string, payload []byte, params EncryptOpts) error {
	// we are creating command that encrypts the arbitrary bytes, and outputs to Stdout.
	args := []string{"--encrypt", "--quiet", "--output", "-"}

	// armor the output if its provided
	if params.Armor {
		args = append(args, "--armor")
	}

	// this should be removed
	if params.Force {
		args = append(args, "--yes")
	}

	// Iterate over recipients, add them to commend. These recipients will be able to decrypt the message with their private key pair
	for _, rec := range recipients {
		args = append(args, "--recipient", rec)
	}

	// Initially the file descriptor are set to nil, so we need to tell which ones the gpg subprocess will use.
	cmd := exec.Command("gpg", args...)
	// Create io.Reader buffer from the bytes that need to be encrypted
	cmd.Stdin = bytes.NewReader(payload)
	// Write the encrypted data to w io.Writer
	cmd.Stdout = w
	// assign parent's stderr to the stderr fd of gpg subprocess.
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return err
	}

	return nil
}

// gpg wrapper function for decryption.
// It accepts the source of reading and it outputs the decrypted cipher as []byte
func (e *GPG) Decrypt(r io.Reader) ([]byte, error) {
	// create the command instance for decryption.
	cmd := exec.Command("gpg", "--quiet", "--decrypt")

	// gpg uses either FILE PATH or STDIN as reading source.
	// for decrypting, gpg might need the passphrase of the private key, so it spawns the separate process gpg-agent. They talk through UNIX socket, not the file descriptors. Since the cmd.Stdin is now a pipe [io.Reader], the gpg-agent process cannot get the fd of GPG process. In that case, it uses GPG_TTY env variable for tty device. If not found it writes error: nappropriate ioctl for device
	cmd.Stdin = r
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = os.Stderr

	// get the tty from current terminal and set the GPG_TTY variable for gpg-agent and pinentry
	ttyCmd := exec.Command("tty")
	ttyOut, err := ttyCmd.Output()
	if err == nil {
		tty := strings.TrimSpace(string(ttyOut))
		cmd.Env = append(os.Environ(), "GPG_TTY="+tty)
	}

	if err := cmd.Run(); err != nil {
		return nil, err
	}

	return bytes.TrimSpace(buf.Bytes()), nil
}
