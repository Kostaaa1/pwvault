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
	"github.com/Kostaaa1/pass/internal/prompt"
	"github.com/Kostaaa1/pass/internal/pwvault"
	"github.com/Kostaaa1/pass/pkg/tree"
)

func main() {
	prompt.YesOrNo("Are you sure? [y/N]")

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
	case "rm":
		handleRemove(vault)
	default:
		handleRead(vault, cmd)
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
	cmd := flag.NewFlagSet("init", flag.ExitOnError)
	passphrase := cmd.String("passphrase", "", "")
	gpgArgs := cmd.String("gpg", "", "")
	ageArgs := cmd.String("age", "", "")
	backend := cmd.String("b", "gpg", "default encryption backend to use")
	cmd.Parse(os.Args[2:])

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
	cmd := flag.NewFlagSet("insert", flag.ExitOnError)
	backend := cmd.String("b", "gpg", "age | gpg | passphrase")
	cmd.Parse(os.Args[:2])

	t := convertToEncryptionType(*backend)
	name := os.Args[2]

	pw, err := prompt.ReadPassword(name)
	if err != nil {
		fmt.Println(err)
		return
	}

	v.Insert(name, t, pw)
}

func handleRemove(v *pwvault.Vault) {
	cmd := flag.NewFlagSet("rm", flag.ExitOnError)
	cmd.Parse(os.Args[:2])

	name := os.Args[2]
	fmt.Println(name)
}

func handleRead(v *pwvault.Vault, name string) {
	decrypted, err := v.Read(name)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(string(decrypted))
}
