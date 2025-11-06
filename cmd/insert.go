package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	multiline   bool
	forceInsert bool
	echoInsert  bool
	armor       bool
)

var insertCmd = &cobra.Command{
	Use:   "insert",
	Args:  cobra.MinimumNArgs(1),
	Short: "Usage: pass insert [--echo,-e | --multiline,-m] [--force,-f] pass-name",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("insert called", args, multiline, forceInsert, echoInsert, armor)
	},
}

func init() {
	insertCmd.Flags().BoolVarP(&armor, "armor", "a", false, "")
	insertCmd.Flags().BoolVarP(&multiline, "multiline", "m", false, "")
	insertCmd.Flags().BoolVarP(&forceInsert, "force", "f", false, "")
	insertCmd.Flags().BoolVarP(&echoInsert, "echo", "e", false, "")
	rootCmd.AddCommand(insertCmd)
}
