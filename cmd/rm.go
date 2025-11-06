package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	forceRemove     bool
	recursiveRemove bool
)

var rmCmd = &cobra.Command{
	Use:   "rm",
	Short: "Usage: pwvault rm [--recursive,-r] [--force,-f] pass-name",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("rm called", args)
	},
}

func init() {
	rmCmd.PersistentFlags().BoolVarP(&forceRemove, "force", "f", false, "")
	rmCmd.PersistentFlags().BoolVarP(&recursiveRemove, "recursive", "r", false, "")
	rootCmd.AddCommand(rmCmd)
}
