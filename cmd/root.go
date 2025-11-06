package cmd

import (
	"os"

	"github.com/Kostaaa1/pass/internal/fileutil"
	"github.com/Kostaaa1/pass/pkg/tree"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "pwvault",
	Short: "Simple password manager",
	Long:  ``,
	Run: func(cmd *cobra.Command, args []string) {
		root, _ := fileutil.RootPath()
		t := tree.Tree{}
		t.Print(root, "Password Vault")
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
