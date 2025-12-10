package prompt

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"os"
	"runtime"
	"strings"

	"golang.org/x/term"
)

var (
	ErrPasswordNotMatched = errors.New("passwords do not match")
	ErrInvalidTerminal    = errors.New("stdin is not terminal")
)

func realStdin() (isTerm bool, f *os.File, err error) {
	if term.IsTerminal(int(os.Stdin.Fd())) {
		return true, os.Stdin, nil
	}

	p := "/dev/tty"

	switch runtime.GOOS {
	case "windows":
		p = "CON"
	}

	f, err = os.Open(p)
	if err != nil {
		return false, nil, err
	}

	return false, f, nil
}

func readPassword(question string) (pw []byte, err error) {
	isTerm, in, err := realStdin()
	if err != nil {
		return nil, err
	}
	if !isTerm {
		defer in.Close()
	}

	fmt.Print(question)
	pw, err = term.ReadPassword(int(in.Fd()))
	if err != nil {
		return nil, err
	}
	fmt.Println("")

	return bytes.TrimSpace(pw), nil
}

func ReadPassword(name string) ([]byte, error) {
	pw, err := readPassword(fmt.Sprintf("Enter password you want to store for %s: ", name))
	if err != nil {
		return nil, err
	}

	retyped, err := readPassword("Re-enter to confirm: ")
	if err != nil {
		return nil, err
	}

	if !bytes.Equal(pw, retyped) {
		return nil, ErrPasswordNotMatched
	}

	return pw, nil
}

func Multiline(name string) ([]byte, error) {
	isTerm, in, err := realStdin()
	if err != nil {
		return nil, err
	}
	if !isTerm {
		defer in.Close()
	}

	fmt.Printf("Enter message of %s. Press Ctrl+D when finished:\n\n", name)
	var data []byte

	scanner := bufio.NewScanner(in)
	for scanner.Scan() {
		data = append(data, scanner.Bytes()...)
		data = append(data, '\n')
	}

	return bytes.TrimSpace(data), nil
}

func Confirm(question string) (bool, error) {
	isTerm, in, err := realStdin()
	if err != nil {
		return false, err
	}
	if !isTerm {
		defer in.Close()
	}

	fmt.Print(question + " [y/N]: ")
	reader := bufio.NewReader(in)
	line, err := reader.ReadString('\n')
	if err != nil {
		return false, err
	}

	input := strings.TrimSpace(strings.ToLower(line))
	return input == "y" || input == "yes", nil
}
