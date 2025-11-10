/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"github.com/Kostaaa1/pass/internal/fs"
	"github.com/Kostaaa1/pass/pkg/tree"
	"github.com/spf13/cobra"
)

// lsCmd represents the ls command
var lsCmd = &cobra.Command{
	Use:   "ls",
	Short: "List existing passwwords in vault",
	Run: func(cmd *cobra.Command, args []string) {
		root, _ := fs.RootPath()
		printTree(root)
	},
}

func printTree(path string) {
	(tree.Tree{}).Print(path, appName)
}

func init() {
	rootCmd.AddCommand(lsCmd)
}
