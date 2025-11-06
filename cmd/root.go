package cmd

import (
	"fmt"
	"os"

	"github.com/Kostaaa1/pass/internal/fileutil"
	"github.com/Kostaaa1/pass/internal/pwvault"
	"github.com/Kostaaa1/pass/pkg/tree"
	"github.com/spf13/cobra"
)

var (
	copy bool
)

var rootCmd = &cobra.Command{
	Use:   "pwvault",
	Short: "Simple password manager",
	Long:  ``,
	Args:  cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) == 1 {
			b, err := pwvault.Read(args[0])
			if err != nil {
				fmt.Println(err)
				return
			}

			if copy {
			}

			fmt.Println(string(b))
			return
		}

		root, _ := fileutil.RootPath()
		(tree.Tree{}).Print(root, "Password Vault")
		return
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
	rootCmd.Flags().BoolVarP(&copy, "copy", "c", false, "copy to clipboard")
	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
