/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	gpg        []string
	age        []string
	passphrase string
)

// initCmd represents the init command
var initCmd = &cobra.Command{
	Use:   "init",
	Short: "",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("init called", args)
	},
}

func init() {
	rootCmd.PersistentFlags().StringArrayVar(&gpg, "gpg", []string{}, "GPG key IDs or fingerprints to save and use for encryption (repeat --gpg for multiple keys)")
	rootCmd.PersistentFlags().StringArrayVar(&age, "age", []string{}, "")
	rootCmd.PersistentFlags().StringVarP(&passphrase, "passphrase", "p", "", "master password phrase for decrypting the passwords")
	rootCmd.AddCommand(initCmd)
}
