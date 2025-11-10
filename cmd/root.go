package cmd

import (
	"fmt"
	"os"

	"github.com/Kostaaa1/pass/internal/clipboard"
	"github.com/Kostaaa1/pass/internal/pwvault"
	"github.com/spf13/cobra"
)

var (
	appName = "Password Vault"
	copy    bool
)

var rootCmd = &cobra.Command{
	Use:   "pwvault",
	Short: "Simple password manager",
	Long:  ``,
	Args:  cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) == 0 {
			lsCmd.Run(cmd, args)
			return
		}
		handleRead(args[0])
	},
}

func handleRead(name string) {
	b, err := pwvault.Read(name)
	if err != nil {
		fmt.Println(err)
		return
	}

	msg := string(b)

	if copy {
		if err := clipboard.Copy(msg); err != nil {
			fmt.Printf("failed to copy to clipboard: %v\n", err)
		}
	} else {
		fmt.Println(msg)
	}
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().BoolVarP(&copy, "copy", "c", false, "copy to clipboard")
	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
