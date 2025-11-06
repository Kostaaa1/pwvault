/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

	"github.com/Kostaaa1/pass/internal/pwvault"
	"github.com/spf13/cobra"
)

var (
	clipboardCopy = false
)

// readCmd represents the read command
var readCmd = &cobra.Command{
	Use:   "read",
	Short: "A brief description of your command",
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]

		b, err := pwvault.Read(name)
		if err != nil {
			fmt.Println("ERROR: '", err)
			return
		}

		if clipboardCopy {
			fmt.Println("copy to clipboard")
			return
		}

		fmt.Println(string(b))
	},
}

func init() {
	rootCmd.PersistentFlags().BoolVarP(&clipboardCopy, "clip", "c", false, "copy to clipboard")
	rootCmd.AddCommand(readCmd)

	// Here you will define your flags and configuration settings.
	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// readCmd.PersistentFlags().String("foo", "", "A help for foo")
	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// readCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
