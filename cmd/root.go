package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var (
	appName = "Password Vault"
	copy    = false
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
		showCmd.Run(cmd, args)
	},
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().BoolVarP(&copy, "copy", "c", false, "copy to clipboard")
	rootCmd.Flags().BoolP("import", "i", false, "Import passwords.")
	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
