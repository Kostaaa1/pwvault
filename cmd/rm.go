package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	force     bool
	recursive bool
)

var rmCmd = &cobra.Command{
	Use:   "rm",
	Short: "Usage: pwvault rm [--recursive,-r] [--force,-f] entry-name",
	Args:  cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]
		fmt.Println("called", name)
		// paths := buildEntryPaths(name)

		// data, err := prepareVault(nil)
		// if err != nil {
		// 	fmt.Println(err)
		// 	return
		// }

		// path := filepath.Join(data.root, name)

		// info, err := os.Stat(path)
		// if err != nil && os.IsNotExist(err) {
		// 	t, err := discoverEncryptionType(path, name)
		// 	if err != nil {
		// 		fmt.Println(err)
		// 		return
		// 	}
		// 	path = path + t.FileExt()
		// }

		// if !force {
		// 	question := fmt.Sprintf("Are you sure you would like to delete %s?", name)
		// 	if answer := prompt.Confirm(question); !answer {
		// 		return
		// 	}
		// }

		// if info != nil && info.IsDir() {
		// 	if recursive {
		// 		if err := fs.WalkAndRemove(path); err != nil {
		// 			fmt.Println(err)
		// 			return
		// 		}
		// 		return
		// 	}
		// 	fmt.Printf("rm: '%s': is a directory\n", name)
		// 	return
		// }

		// if err := fs.RemoveWithEmptyEntries(data.root, path); err != nil {
		// 	fmt.Println(err)
		// 	return
		// }
	},
}

func init() {
	rmCmd.Flags().BoolVarP(&force, "force", "f", false, "You won't be prompted for confirmation")
	rmCmd.Flags().BoolVarP(&recursive, "recursive", "r", false, "Recursive remove")
	rootCmd.AddCommand(rmCmd)
}
