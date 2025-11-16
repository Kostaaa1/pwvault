package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	filterColumns []string
	entryName     string
	importPath    string
)

var importCmd = &cobra.Command{
	Use:   "import",
	Short: "Import passwords from CSV | JSON | YAML files",
	Args:  cobra.MaximumNArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("import called", args)
	},
}

// data, err := prepareVault(nil)
// if err != nil {
// 	fmt.Println(err)
// 	return
// }
// v := pwvault.New(data.config)

// if len(entriesToImport) > 0 {
// 	if err := v.ImportEntries(entriesToImport[0], data.root, data.enc); err != nil {
// 		fmt.Println(err)
// 	}
// 	return
// }
// if len(entriesToExport) > 0 {
// 	return
// }

func init() {
	importCmd.Flags().StringVarP(&importPath, "import", "i", "", "")
	rootCmd.AddCommand(importCmd)
}
