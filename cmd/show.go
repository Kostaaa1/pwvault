/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Kostaaa1/pass/internal/clipboard"
	"github.com/Kostaaa1/pass/internal/encryptor"
	"github.com/Kostaaa1/pass/internal/fs"
	"github.com/Kostaaa1/pass/pkg/tree"
	"github.com/spf13/cobra"
)

var showCmd = &cobra.Command{
	Use:   "show",
	Short: "show the password for specific entry name",
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]

		root, err := fs.RootPath()
		if err != nil {
			fmt.Println(err)
			return
		}
		fullPath := filepath.Join(root, name)

		info, err := os.Stat(fullPath)
		if err == nil && info.IsDir() {
			(tree.Tree{}).Print(fullPath, info.Name())
			return
		}

		t, err := discoverEncryptionType(fullPath, name)
		if err != nil {
			fmt.Println(err)
			return
		}

		fullPath = fullPath + t.FileExt()

		e, err := encryptor.New(t)
		if err != nil {
			fmt.Println(err)
			return
		}

		data, err := e.Decrypt(fullPath)
		if err != nil {
			fmt.Println(err)
			return
		}

		if copy {
			fmt.Printf("Copied %s to clipboard: Clearing in %s seconds.\n", name, clipboard.Expire.String())
			clipboard.Copy(string(data))
		} else {
			fmt.Println(string(data))
		}
	},
}

func init() {
	rootCmd.AddCommand(showCmd)
}
