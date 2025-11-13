package cmd

import (
	"fmt"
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

		// if _, err := os.Stat(pathWithType); err == nil {
		// 	q := fmt.Sprintf("Password already exists for '%s'. Overwrite it? [Y/n] ", name)
		// 	answer, err := prompt.Confirm(q)
		// 	if err != nil {
		// 		fmt.Println(err)
		// 		return
		// 	}
		// 	if !answer {
		// 		return
		// 	}
		// }

		data, err := getDataForEncryption(name)
		if err != nil {
			fmt.Println(err)
			return
		}

		if err := os.MkdirAll(filepath.Dir(pathWithType), 0700); err != nil {
			fmt.Println(err)
			return
		}

		e, err := encryptor.New(t)
		if err != nil {
			fmt.Println(err)
			return
		}

		if err := e.Encrypt(pathWithType, data); err != nil {
			fmt.Println(err)
			return
		}

		if err := os.Chmod(pathWithType, 0600); err != nil {
			fmt.Println(err)
			return
		}
	},
}

func getDataForEncryption(name string) ([]byte, error) {
	var data []byte
	var err error

	if multiline {
		data, err = prompt.Multiline(name)
	} else {
		data, err = prompt.ReadPassword(name)
	}

	if err != nil {
		return nil, err
	}

	return data, nil
}

func init() {
	insertCmd.Flags().BoolVarP(&armor, "armor", "a", false, "")
	insertCmd.Flags().StringVarP(&backend, "backend", "b", "gpg", "gpg | age | passphrase")
	insertCmd.Flags().BoolVarP(&multiline, "multiline", "m", false, "")
	insertCmd.Flags().BoolVarP(&forceInsert, "force", "f", false, "")
	insertCmd.Flags().BoolVarP(&echoInsert, "echo", "e", false, "")
	rootCmd.AddCommand(insertCmd)
}
