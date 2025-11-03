package main

import (
	"flag"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/Kostaaa1/pass/internal/config"
	"github.com/Kostaaa1/pass/internal/encryptor"
	"github.com/Kostaaa1/pass/internal/fileutil"
	"github.com/Kostaaa1/pass/internal/pwvault"
)

const colorNone = "\033[0m"

func geDirColor() string {
	lsColors := os.Getenv("LS_COLORS")
	if lsColors == "" {
		return "\033[0;31m"
	}

	fmt.Println(lsColors)

	parts := strings.Split(lsColors, ":")
	for _, p := range parts {
		if strings.HasPrefix(p, "di=") {
			code := strings.TrimPrefix(p, "di=")
			return fmt.Sprintf("\033[%sm", code)
		}
	}

	return "\033[0;31m"
}

func main() {
	if len(os.Args) == 1 {
		printTree(nil)
		return
	}

	cmd := os.Args[1]

	vault := pwvault.New()

	switch cmd {
	case "init":
		handleInit(vault)
	case "insert":
		handleInsert(vault)
	default:
		handleShow(vault, cmd)
	}
}

func printTree(n *string) {
	root, _ := fileutil.RootPath()
	if n != nil {
		root = filepath.Join(root, *n)
	}

	dirColor := geDirColor()

	fmt.Println("Password Vault")

	filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		name := d.Name()

		if strings.HasPrefix(name, ".") {
			if path != root && d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		l := strings.TrimPrefix(filepath.Dir(path), root)

		prefixLen := len(l)
		if prefixLen > 0 {
			prefixLen -= 2
		}

		prefix := strings.Repeat(" ", prefixLen)
		connector := "└──"

		if d.IsDir() {
			fmt.Printf("%s%s%s %s\n", prefix, connector, dirColor, name)
		} else {
			fmt.Printf("%s%s%s%s %s\n", colorNone, prefix, connector, colorNone, name)
		}

		return nil
	})
}

func parseCommaArgs(args string) []string {
	parts := strings.Split(args, ",")
	data := make([]string, len(parts))
	for i, part := range parts {
		data[i] = strings.TrimSpace(part)
	}
	return data
}

func convertToEncryptionType(s string) encryptor.Type {
	typ := encryptor.Type(s)
	if !typ.IsValid() {
		log.Fatal("invalid backend type provided")
	}
	return typ
}

func handleInit(v *pwvault.Vault) {
	initCmd := flag.NewFlagSet("init", flag.ExitOnError)
	passphrase := initCmd.String("passphrase", "", "")
	gpgArgs := initCmd.String("gpg", "", "")
	ageArgs := initCmd.String("age", "", "")
	backend := initCmd.String("b", "gpg", "default encryption backend to use")
	initCmd.Parse(os.Args[2:])

	if *ageArgs == "" && *gpgArgs == "" && *passphrase == "" {
		log.Fatal("encryption ids not provided")
	}

	c := &config.Config{}

	if *ageArgs != "" {
		age := parseCommaArgs(*ageArgs)
		c.Asymmetric.Age = age
	}

	if *gpgArgs != "" {
		gpg := parseCommaArgs(*gpgArgs)
		c.Asymmetric.GPG = gpg
	}

	if *passphrase != "" {
	}

	if *backend != "" {
		typ := convertToEncryptionType(*backend)
		c.DefaultEncryption = typ.String()
	}

	v.Init(c)
}

func handleInsert(v *pwvault.Vault) {
	// ./pwvault insert Email/myemail@gmail.com
	insertCmd := flag.NewFlagSet("insert", flag.ExitOnError)
	backend := insertCmd.String("b", "gpg", "age | gpg | passphrase")
	insertCmd.Parse(os.Args[:2])

	t := convertToEncryptionType(*backend)
	name := os.Args[2]

	passwordExample := "SKRTTTTTTTTT"
	v.Insert(name, t, passwordExample)
}

func handleShow(v *pwvault.Vault, name string) {
	v.Read(name)
}
