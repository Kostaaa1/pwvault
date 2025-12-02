package prompt

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/Kostaaa1/pass/internal/crypto"
	"golang.org/x/term"
)

var (
	ErrPasswordNotMatched = errors.New("error: the entered passwords do not match")
)

func readPassword(question string) []byte {
	fmt.Print(question)
	byteInput, _ := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println("")
	return bytes.TrimSpace(byteInput)
}

func ReadPassword(name string) ([]byte, error) {
	pw := readPassword(fmt.Sprintf("Enter password you want to store for %s: ", name))
	retyped := readPassword("Re-enter to confirm: ")
	if !bytes.Equal(pw, retyped) {
		return nil, ErrPasswordNotMatched
	}

	return pw, nil
}

func ReadMasterPassword(name string) (string, error) {
	pw := readPassword(fmt.Sprintf("Enter your master password (used to encrypt and unlock this secret) for %s: ", name))

	retyped := readPassword("Re-enter master password to confirm: ")
	if !bytes.Equal(pw, retyped) {
		return "", ErrPasswordNotMatched
	}

	p := crypto.Argon2Params()

	encoded, err := crypto.GeneratePasswordHash(pw, &p)
	if err != nil {
		return "", err
	}

	return encoded, nil
}

func Multiline(name string) ([]byte, error) {
	fmt.Printf("Enter message of %s. Press Ctrl+D when finished:\n\n", name)

	var data []byte

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		data = append(data, scanner.Bytes()...)
		data = append(data, '\n')
	}

	return bytes.TrimSpace(data), nil
}

func Confirm(question string) bool {
	fmt.Print(question + " [y/N]: ")
	reader := bufio.NewReader(os.Stdin)
	line, err := reader.ReadString('\n')
	if err != nil {
		return false
	}
	input := strings.TrimSpace(strings.ToLower(line))
	return input == "y" || input == "yes"
}
