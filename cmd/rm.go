package cmd

import (
	"fmt"

	"github.com/Kostaaa1/pass/internal/pwvault"
	"github.com/spf13/cobra"
)

var (
	forceRemove     bool
	recursiveRemove bool
)

var rmCmd = &cobra.Command{
	Use:   "rm",
	Short: "Usage: pwvault rm [--recursive,-r] [--force,-f] pass-name",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]
		if err := pwvault.Remove(name); err != nil {
			fmt.Println(err)
			return
		}
	},
}

func init() {
	rmCmd.PersistentFlags().BoolVarP(&forceRemove, "force", "f", false, "")
	rmCmd.PersistentFlags().BoolVarP(&recursiveRemove, "recursive", "r", false, "")
	rootCmd.AddCommand(rmCmd)
}
