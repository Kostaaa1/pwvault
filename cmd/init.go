/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

	"github.com/Kostaaa1/pass/internal/config"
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

		c := &config.Config{
			DefaultEncryption: "",
			Secrets: config.Secrets{
				Symmetric:  config.Symmetric{},
				Asymmetric: config.Asymmetric{},
			},
		}

		if _, err := config.Init(nil, c); err != nil {
			fmt.Println("failed to initialize the config: %w\nn", err)
			return
		}

		fmt.Println("Password vault initialized")
	},
}

func init() {
	rootCmd.Flags().StringArrayVar(&gpg, "gpg", []string{}, "GPG key IDs or fingerprints to save and use for encryption (repeat --gpg for multiple keys)")
	rootCmd.Flags().StringArrayVar(&age, "age", []string{}, "")
	rootCmd.Flags().StringVarP(&passphrase, "passphrase", "p", "", "master password phrase for decrypting the passwords")
	rootCmd.AddCommand(initCmd)
}
