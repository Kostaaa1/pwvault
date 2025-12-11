/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"log"

	"github.com/Kostaaa1/pass/internal/pwvault"
	"github.com/Kostaaa1/pass/internal/pwvault/storage"
	"github.com/spf13/cobra"
)

var showCmd = &cobra.Command{
	Use:   "show",
	Short: "show the password for specific entry name",
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]

		storage, err := storage.NewFileStorage(storage.CodecJSON)
		if err != nil {
			log.Println(err)
			return
		}

		vault := pwvault.New(storage)

		entry, err := vault.Get(name)
		if err != nil {
			log.Println(err)
			return
		}

		fmt.Println(entry)

		// data, err := prepareVault(nil)
		// if err != nil {
		// 	fmt.Println(err)
		// 	return
		// }

		// path := filepath.Join(data.root, name)

		// info, err := os.Stat(path)
		// if err == nil && info.IsDir() {
		// 	(tree.Tree{}).Print(path, info.Name())
		// 	return
		// }

		// t, err := discoverEncryptionType(path, name)
		// if err != nil {
		// 	fmt.Println(err)
		// 	return
		// }

		// e := crypto.New(t, data.config.Recipients)

		// msg, err := e.Decrypt(path + t.FileExt())
		// if err != nil {
		// 	fmt.Println(err)
		// 	return
		// }

		// if copy {
		// 	fmt.Printf("Copied %s to clipboard: Clearing in %s seconds.\n", name, clipboard.Expire.String())
		// 	clipboard.Copy(string(msg))
		// } else {
		// 	fmt.Println(string(msg))
		// }
	},
}

func init() {
	rootCmd.AddCommand(showCmd)
}
