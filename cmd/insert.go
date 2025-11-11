package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Kostaaa1/pass/internal/config"
	"github.com/Kostaaa1/pass/internal/encryptor"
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

		path, t, err := buildPath(name, backend)
		if err != nil {
			fmt.Println(err)
			return
		}

		if _, err := os.Stat(path); err == nil && !forceInsert {
			// TODO: redefine questions in separate packages
			q := "Password already exists for '%s'. Overwrite it? [Y/n] "

			answer, err := prompt.Confirm(q)
			if err != nil {
				fmt.Println(err)
				return
			}

			if !answer {
				return
			}
		}

		var data []byte

		if multiline {
			// handle multiline
		} else {
			data, err = prompt.ReadPassword(name)
			if err != nil {
				fmt.Println(err)
				return
			}
		}

		e, err := encryptor.New(t)
		if err != nil {
			fmt.Println(err)
			return
		}

		if err := e.Encrypt(path, data); err != nil {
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

func buildPath(name, backend string) (string, encryptor.Type, error) {
	t, err := encryptor.TypeFromString(backend)
	if err != nil {
		return "", -1, err
	}

	sepID := strings.LastIndexByte(name, os.PathSeparator)
	dir := name[:sepID]
	filename := name[sepID+1:]

	dirWithRoot, err := config.Init(&dir, nil)
	if err != nil {
		return "", -1, err
	}

	return filepath.Join(dirWithRoot, filename+t.FileExt()), t, nil
}
