package prompt

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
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

type passwordReader int

func (r passwordReader) Read(buf []byte) (int, error) {
	return unix.Read(int(r), buf)
}

func readPasswordLine(reader io.Reader) ([]byte, error) {
	var buf [1]byte
	var ret []byte

	for {
		n, err := reader.Read(buf[:])
		fmt.Println("READING: ", buf[0])
		if n > 0 {
			switch buf[0] {
			case '\b':
				if len(ret) > 0 {
					ret = ret[:len(ret)-1]
				}
			case '\n':
				if runtime.GOOS != "windows" {
					return ret, nil
				}
				// otherwise ignore \n
			case '\r':
				if runtime.GOOS == "windows" {
					return ret, nil
				}
				// otherwise ignore \r
			default:
				ret = append(ret, buf[0])
			}
			continue
		}
		if err != nil {
			if err == io.EOF && len(ret) > 0 {
				return ret, nil
			}
			return ret, err
		}
	}
}

func Confirm(question string) (bool, error) {
	fmt.Print(question)
	fd := int(os.Stdin.Fd())

	termios, err := unix.IoctlGetTermios(fd, unix.TIOCGETA)
	if err != nil {
		return false, err
	}

	newState := *termios
	newState.Lflag &^= unix.ECHO | unix.ICANON
	newState.Lflag |= unix.ISIG
	newState.Iflag |= unix.ICRNL

	if err := unix.IoctlSetTermios(fd, unix.TIOCSETA, &newState); err != nil {
		return false, err
	}
	defer unix.IoctlSetTermios(fd, unix.TIOCSETA, termios)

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
