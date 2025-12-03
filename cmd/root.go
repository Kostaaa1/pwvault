package cmd

import (
	"os"
	"path/filepath"

	"github.com/Kostaaa1/pass/internal/fs"
	"github.com/spf13/cobra"
)

var (
	appName = "Password Vault"
	copy    = false
)

var rootCmd = &cobra.Command{
	Use:   "pwvault",
	Short: "Simple password manager",
	Long:  ``,
	Args:  cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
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

		if len(args) == 0 {
			lsCmd.Run(cmd, args)
			return
		}

		showCmd.Run(cmd, args)
	},
}

type entryPaths struct {
	root string
	dir  string
	name string
	meta string
	enc  string
}

func buildEntryPaths(name string) (*entryPaths, error) {
	root, err := fs.PersistRootPath()
	if err != nil {
		return nil, err
	}

	dir, file := filepath.Split(name)
	entryDir := filepath.Join(root, dir)

	return &entryPaths{
		root: root,
		dir:  entryDir,
		name: file,
		meta: filepath.Join(entryDir, "."+file+".meta.yaml"),
		enc:  filepath.Join(entryDir, file+".enc"),
	}, nil
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().BoolVarP(&copy, "copy", "c", false, "copy to clipboard")
}
