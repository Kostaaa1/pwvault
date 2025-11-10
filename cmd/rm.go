package cmd

import (
	"fmt"

	"github.com/Kostaaa1/pass/internal/pwvault"
	"github.com/spf13/cobra"
)

var (
	force     bool
	recursive bool
)

var rmCmd = &cobra.Command{
	Use:   "rm",
	Short: "Usage: pwvault rm [--recursive,-r] [--force,-f] pass-name",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		err := pwvault.Remove(args[0], force, recursive)
		if err != nil {
			fmt.Println(err)
			return
		}
	},
}

func init() {
	rmCmd.Flags().BoolVarP(&force, "force", "f", false, "You won't be prompted for confirmation")
	rmCmd.Flags().BoolVarP(&recursive, "recursive", "r", false, "Recursive remove")
	rootCmd.AddCommand(rmCmd)
}
