package prompt

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/sys/unix"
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

// why the fuck am i using termios... just use scanner with os.Stdin
func Confirm(question string) (bool, error) {
	fmt.Print(question)

	fd := int(os.Stdin.Fd())
	termios, err := unix.IoctlGetTermios(fd, getTermios)
	if err != nil {
		return false, err
	}

	// copy current terminal so we can set it back when this functions finishes
	newState := *termios
	// LFlag (local flags) is a bitmask - option
	// Turn on canonical mode (disable raw mode) - enforce line buffering
	newState.Lflag |= unix.ICANON
	// turn on bit that enables signal processing - allow terminal to generate signals
	// Ctrl+c -> SIGINT
	// Ctrl+z -> SIGTSTP
	// Ctrl+/ -> SIGQUIT
	newState.Lflag |= unix.ISIG

	// Modify input flag - converts cariange (\r) to newline (\n) (for enter press)
	newState.Iflag |= unix.ICRNL

	if err := unix.IoctlSetTermios(fd, setTermios, &newState); err != nil {
		return false, err
	}
	defer unix.IoctlSetTermios(fd, setTermios, termios)

	var b [1]byte
	var ret []byte

	answer := false

	for {
		n, err := unix.Read(fd, b[:])
		if err != nil {
			if err == io.EOF {
				break
			}
			return false, err
		}

		if n > 0 {
			switch b[0] {
			case '\b':
				if len(ret) > 0 {
					ret = ret[:len(ret)-1]
				}
			case '\n':
				input := strings.ToLower(string(ret))
				if input == "y" || input == "yes" {
					answer = true
				}
				return answer, nil
			default:
				ret = append(ret, b[0])
			}
		}
	}

	return answer, nil
}
