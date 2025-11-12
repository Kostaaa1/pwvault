package cmd

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/Kostaaa1/pass/internal/encryptor"
	"github.com/Kostaaa1/pass/internal/fs"
	"github.com/Kostaaa1/pass/internal/prompt"
	"github.com/spf13/cobra"
)

var (
	multiline   bool
	forceInsert bool
	echoInsert  bool
	armor       bool
	backend     string
)

var insertCmd = &cobra.Command{
	Use:   "insert",
	Args:  cobra.MinimumNArgs(1),
	Short: "Usage: pass insert [--echo,-e | --multiline,-m] [--force,-f] pass-name",
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]

		t, err := encryptor.TypeFromString(backend)
		if err != nil {
			fmt.Println(err)
			return
		}

		root, err := fs.RootPath()
		if err != nil {
			fmt.Println(err)
			return
		}
		path := filepath.Join(root, name)
		pathWithType := path + t.FileExt()

		if _, err := os.Stat(pathWithType); err == nil {
			question := fmt.Sprintf("Password already exists for '%s'. Overwrite it? [Y/n] ", name)
			answer, err := prompt.Confirm(question)
			if err != nil {
				fmt.Println(err)
				return
			}

			if !answer {
				return
			}
		}

		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			log.Fatal(err)
			return
		}

		f, err := os.OpenFile(pathWithType, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
		if err != nil {
			log.Fatal(err)
			return
		}
		defer f.Close()

		data, err := getDataForEncryption(name)
		if err != nil {
			fmt.Println(err)
			return
		}

		e, err := encryptor.New(t)
		if err != nil {
			fmt.Println(err)
			return
		}

		if err := e.Encrypt(f, data); err != nil {
			fmt.Println(err)
			return
		}
	},
}

func init() {
	insertCmd.Flags().BoolVarP(&armor, "armor", "a", false, "")
	insertCmd.Flags().StringVarP(&backend, "backend", "b", "gpg", "gpg | age | passphrase")
	insertCmd.Flags().BoolVarP(&multiline, "multiline", "m", false, "")
	insertCmd.Flags().BoolVarP(&forceInsert, "force", "f", false, "")
	insertCmd.Flags().BoolVarP(&echoInsert, "echo", "e", false, "")
	rootCmd.AddCommand(insertCmd)
}

func getDataForEncryption(name string) ([]byte, error) {
	fmt.Println("CALLED:")
	var data []byte
	var err error

	if multiline {
		// handle multiline
	} else {
		data, err = prompt.ReadPassword(name)
	}

	if err != nil {
		return nil, err
	}

	return data, nil
}

// func buildPath(name, backend string) (string, encryptor.Type, error) {
// 	t, err := encryptor.TypeFromString(backend)
// 	if err != nil {
// 		return "", -1, err
// 	}

// 	sepID := strings.LastIndexByte(name, os.PathSeparator)
// 	dir := name[:sepID]
// 	filename := name[sepID+1:]

// 	dirWithRoot, err := config.Init(&dir, nil)
// 	if err != nil {
// 		return "", -1, err
// 	}

// 	return filepath.Join(dirWithRoot, filename+t.FileExt()), t, nil
// }
