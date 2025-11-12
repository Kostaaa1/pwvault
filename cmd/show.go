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

// showCmd represents the show command
var showCmd = &cobra.Command{
	Use:   "show",
	Short: "show the password for specific name",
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
		fmt.Println(fullPath)

		f, err := os.OpenFile(fullPath, os.O_RDONLY, 0600)
		if err != nil {
			fmt.Println(err)
			return
		}
		defer f.Close()

		e, err := encryptor.New(t)
		if err != nil {
			fmt.Println(err)
			return
		}

		data, err := e.Decrypt(f)
		if err != nil {
			fmt.Println(err)
			return
		}

		if copy {
			clipboard.Copy(string(data))
		} else {
			fmt.Println(string(data))
		}
	},
}

func init() {
	rootCmd.AddCommand(showCmd)
}
