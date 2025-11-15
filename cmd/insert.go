package cmd

import (
	"fmt"
	"path/filepath"

	"github.com/Kostaaa1/pass/internal/encryptor"
	"github.com/Kostaaa1/pass/internal/fs"
	"github.com/Kostaaa1/pass/internal/prompt"
	"github.com/Kostaaa1/pass/internal/pwvault"
	"github.com/spf13/cobra"
)

var (
	multiline   bool
	forceInsert bool
	armor       bool
	backend     string
)

var insertCmd = &cobra.Command{
	Use:   "insert",
	Args:  cobra.MinimumNArgs(1),
	Short: "Usage: pwvault insert [--multiline,-m] [--force,-f] entry-name",
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]

		t, filePath, err := resolveEncryptorAndPath(name, backend)
		if err != nil {
			fmt.Println(err)
			return
		}

		data, err := collectData(name)
		if err != nil {
			fmt.Println(err)
			return
		}

		params := pwvault.InsertParams{
			Type: t,
			Path: filePath,
			Msg:  data,
			Opts: encryptor.EncryptOpts{
				Force: force,
				Armor: armor,
			},
		}

		if err := pwvault.Insert(params); err != nil {
			fmt.Println(err)
			return
		}
	},
}

func resolveEncryptorAndPath(name, backend string) (encryptor.Type, string, error) {
	encType, err := encryptor.TypeFromString(backend)
	if err != nil {
		return -1, "", err
	}

	root, err := fs.RootPath()
	if err != nil {
		return -1, "", err
	}
	filePath := filepath.Join(root, name)

	return encType, filePath + encType.FileExt(), nil
}

// func saveEncrypted(encType encryptor.Type, path string, data []byte) error {
// 	if err := fs.Mkdir(filepath.Dir(path)); err != nil {
// 		return err
// 	}

// 	e, err := encryptor.New(encType)
// 	if err != nil {
// 		return err
// 	}

// 	params := encryptor.EncryptOpts{
// 		Armor: armor,
// 		Force: forceInsert,
// 	}

// 	if err := e.Encrypt(path, data, params); err != nil {
// 		return err
// 	}

// 	if err := os.Chmod(path, 0600); err != nil {
// 		return err
// 	}

// 	return nil
// }

func collectData(name string) ([]byte, error) {
	if multiline {
		return prompt.Multiline(name)
	}
	return prompt.ReadPassword(name)
}

func init() {
	insertCmd.Flags().StringVarP(&backend, "backend", "b", "gpg", "gpg | age | passphrase")
	insertCmd.Flags().BoolVarP(&armor, "armor", "a", false, "")
	insertCmd.Flags().BoolVarP(&multiline, "multiline", "m", false, "")
	insertCmd.Flags().BoolVarP(&forceInsert, "force", "f", false, "")
	rootCmd.AddCommand(insertCmd)
}
