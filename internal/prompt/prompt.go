package prompt

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"os"
	"strings"

	"golang.org/x/term"
)

func readPassword(question string) []byte {
	fmt.Print(question)
	byteInput, _ := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println("")
	return bytes.TrimSpace(byteInput)
}

func ReadPassword(name string) ([]byte, error) {
	pw := readPassword(fmt.Sprintf("Enter password for %s: ", name))
	pw2 := readPassword(fmt.Sprintf("Retype password for %s: ", name))
	if string(pw) != string(pw2) {
		return nil, errors.New("error: the entered passwords do not match")
	}
	return pw, nil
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
