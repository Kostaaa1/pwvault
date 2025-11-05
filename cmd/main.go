package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/Kostaaa1/pass/internal/config"
	"github.com/Kostaaa1/pass/internal/encryptor"
	"github.com/Kostaaa1/pass/internal/fileutil"
	"github.com/Kostaaa1/pass/internal/pwvault"
	"github.com/Kostaaa1/pass/pkg/tree"
)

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

	t := tree.Tree{}
	t.Print(root, "Password Vault")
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
	insertCmd := flag.NewFlagSet("insert", flag.ExitOnError)
	backend := insertCmd.String("b", "gpg", "age | gpg | passphrase")
	insertCmd.Parse(os.Args[:2])

	t := convertToEncryptionType(*backend)
	name := os.Args[2]

	passwordExample := "SKRTTTTTTTTT"
	v.Insert(name, t, passwordExample)
}

func handleShow(v *pwvault.Vault, name string) {
	decrypted, err := v.Read(name)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(string(decrypted))
}
