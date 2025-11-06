/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package main

import "github.com/Kostaaa1/pass/cmd"

func main() {
	cmd.Execute()
}

// package main

// func main() {
// 	if len(os.Args) == 1 {
// 		printTree(nil)
// 		return
// 	}

// 	cmd := os.Args[1]
// 	vault := pwvault.New()

// 	switch cmd {
// 	case "init":
// 		handleInit(vault)
// 	case "insert":
// 		handleInsert(vault)
// 	case "rm":
// 		handleRemove(vault, os.Args[2:]...)
// 	default:
// 		handleRead(vault, cmd)
// 	}
// }

// func printTree(n *string) {
// 	root, _ := fileutil.RootPath()
// 	if n != nil {
// 		root = filepath.Join(root, *n)
// 	}
// 	t := tree.Tree{}
// 	t.Print(root, "Password Vault")
// }

// func parseCommaArgs(args string) []string {
// 	parts := strings.Split(args, ",")
// 	data := make([]string, len(parts))
// 	for i, part := range parts {
// 		data[i] = strings.TrimSpace(part)
// 	}
// 	return data
// }

// func handleInit(v *pwvault.Vault) {
// 	cmd := flag.NewFlagSet("init", flag.ExitOnError)
// 	passphrase := cmd.String("passphrase", "", "")
// 	gpgArgs := cmd.String("gpg", "", "")
// 	ageArgs := cmd.String("age", "", "")
// 	backend := cmd.String("b", "gpg", "default encryption backend to use")
// 	cmd.Parse(os.Args[2:])

// 	if *ageArgs == "" && *gpgArgs == "" && *passphrase == "" {
// 		log.Fatal("encryption ids not provided")
// 	}

// 	c := &config.Config{}

// 	if *ageArgs != "" {
// 		age := parseCommaArgs(*ageArgs)
// 		c.Asymmetric.Age = age
// 	}

// 	if *gpgArgs != "" {
// 		gpg := parseCommaArgs(*gpgArgs)
// 		c.Asymmetric.GPG = gpg
// 	}

// 	if *passphrase != "" {
// 	}

// 	if *backend != "" {
// 		t, err := encryptor.TypeFromString(*backend)
// 		if err != nil {
// 			fmt.Println(err)
// 			return
// 		}

// 		c.DefaultEncryption = t.String()
// 	}

// 	v.Init(c)
// }

// func handleInsert(v *pwvault.Vault, args ...string) {
// 	cmd := flag.NewFlagSet("insert", flag.ExitOnError)
// 	backend := cmd.String("b", "gpg", "age | gpg | passphrase")
// 	cmd.Usage = func() {
// 		fmt.Println("insert cmd usage")
// 	}
// 	cmd.Parse(args)

// 	fmt.Println(cmd.Args(), cmd.NArg(), *backend)

// 	if cmd.NArg() != 1 {
// 		cmd.Usage()
// 		os.Exit(1)
// 	}

// 	fmt.Println("succes")
// 	return

// 	t, err := encryptor.TypeFromString(*backend)
// 	if err != nil {
// 		fmt.Println(err)
// 		return
// 	}

// 	name := cmd.Arg(1)

// 	pw, err := prompt.ReadPassword(name)
// 	if err != nil {
// 		fmt.Println(err)
// 		return
// 	}

// 	v.Insert(name, t, pw)
// }

// func handleRemove(v *pwvault.Vault, args ...string) {
// 	var recursive, force bool

// 	cmd := flag.NewFlagSet("rm", flag.ExitOnError)
// 	cmd.Usage = func() {
// 		fmt.Fprintf(os.Stderr, "Usage: pwvault rm <name>\n")
// 	}
// 	cmd.BoolVar(&force, "f", false, "")
// 	cmd.BoolVar(&force, "force", false, "")
// 	cmd.BoolVar(&recursive, "r", false, "")
// 	cmd.BoolVar(&recursive, "recursive", false, "")
// 	cmd.Parse(args)

// 	fmt.Println(cmd.Args(), cmd.NArg(), force, recursive)

// 	if cmd.NArg() != 1 {
// 		cmd.Usage()
// 		os.Exit(1)
// 	}

// 	name := cmd.Arg(0)
// 	fmt.Println("remove success: ", name)
// 	return

// 	if err := v.Remove(name); err != nil {
// 		fmt.Println(err)
// 	}
// }

// func handleRead(v *pwvault.Vault, name string) {
// 	decrypted, err := v.Read(name)
// 	if err != nil {
// 		fmt.Println(err)
// 		return
// 	}
// 	fmt.Println(string(decrypted))
// }
