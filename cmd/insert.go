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
	Short: "Usage: pass insert [--echo,-e | --multiline,-m] [--force,-f] pass-name",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("insert called", args, multiline, forceInsert, echoInsert, armor)
	},
}

func init() {
	insertCmd.PersistentFlags().BoolVarP(&armor, "armor", "a", false, "")
	insertCmd.PersistentFlags().BoolVarP(&multiline, "multiline", "m", false, "")
	insertCmd.PersistentFlags().BoolVarP(&forceInsert, "force", "f", false, "")
	insertCmd.PersistentFlags().BoolVarP(&echoInsert, "echo", "e", false, "")
	rootCmd.AddCommand(insertCmd)
}
