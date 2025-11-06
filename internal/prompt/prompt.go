package prompt

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"strings"

	"golang.org/x/sys/unix"
	"golang.org/x/term"
)

func readPassword(question string) []byte {
	fmt.Println(question)
	byteInput, _ := term.ReadPassword(int(os.Stdin.Fd()))
	return bytes.TrimSpace(byteInput)
}

func ReadPassword(name string) ([]byte, error) {
	pw := readPassword(fmt.Sprintf("Enter password for %s: ", name))
	fmt.Println("")
	pw2 := readPassword(fmt.Sprintf("Retype password for %s: ", name))
	fmt.Println("")

	if string(pw) != string(pw2) {
		return nil, errors.New("error: the entered passwords do not match")
	}

	return pw, nil
}

func Confirm(question string) (bool, error) {
	fmt.Print(question)
	fd := int(os.Stdin.Fd())

	termios, err := unix.IoctlGetTermios(fd, unix.TCGETS)
	if err != nil {
		return false, err
	}

	newState := *termios
	newState.Lflag &^= unix.ECHO | unix.ICANON
	newState.Lflag |= unix.ISIG
	newState.Iflag |= unix.ICRNL

	if err := unix.IoctlSetTermios(fd, unix.TCSETS, &newState); err != nil {
		return false, err
	}
	defer unix.IoctlSetTermios(fd, unix.TCSETS, termios)

	var b [1]byte
	_, err = unix.Read(fd, b[:])
	if err != nil {
		return false, err
	}

	fmt.Println()

	switch strings.ToLower(string(b[0])) {
	case "\n", "y":
		return true, nil
	case "n":
		return false, nil
	default:
		return false, nil
	}
}
