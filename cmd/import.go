package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	filterHeaders []string
	entryName     string
	importPath    string
)

var importCmd = &cobra.Command{
	Use:   "import",
	Short: "Import passwords from CSV | JSON | YAML files",
	Args:  cobra.MatchAll(cobra.MinimumNArgs(1), cobra.MaximumNArgs(2)),
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("called import", args)

		// srcPath := args[0]

		// entryName := ""
		// if len(args) > 1 {
		// 	entryName = args[1]
		// }

		// vaultCtx, err := prepareVault(nil)
		// if err != nil {
		// 	fmt.Println(err)
		// 	return
		// }

		// dstPath := filepath.Join(vaultCtx.root, entryName)

		// v := pwvault.New(vaultCtx.config)
		// if err := v.Import(srcPath, dstPath, vaultCtx.provider); err != nil {
		// 	fmt.Println(err)
		// }
	},
}

func init() {
	importCmd.Flags().StringVarP(&importPath, "import", "i", "", "")
	rootCmd.AddCommand(importCmd)
}
