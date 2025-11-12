package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Kostaaa1/pass/internal/encryptor"
	"github.com/Kostaaa1/pass/internal/fs"
	"github.com/Kostaaa1/pass/internal/prompt"
	"github.com/spf13/cobra"
)

var (
	force     bool
	recursive bool
)

var rmCmd = &cobra.Command{
	Use:   "rm",
	Short: "Usage: pwvault rm [--recursive,-r] [--force,-f] pass-name",
	Args:  cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]

		root, err := fs.RootPath()
		if err != nil {
			fmt.Println(err)
			return
		}
		path := filepath.Join(root, name)

		info, err := os.Stat(path)
		if err != nil && os.IsNotExist(err) {
			t, err := discoverEncryptionType(path, name)
			if err != nil {
				fmt.Println(err)
				return
			}
			path = path + t.FileExt()
		}

		if !force {
			question := fmt.Sprintf("Are you sure you would like to delete %s? [y/N] ", name)
			if answer, err := prompt.Confirm(question); err != nil {
				fmt.Println(err)
				return
			} else if !answer {
				return
			}
		}

		if info.IsDir() {
			if recursive {
				if err := fs.WalkAndRemove(path); err != nil {
					fmt.Println(err)
					return
				}
				return
			}
			fmt.Printf("rm: '%s': is a directory", name)
			return
		}

		if err := fs.RemoveWithEmptyEntries(root, path); err != nil {
			fmt.Println(err)
			return
		}
		fmt.Printf("rm: removed '%s'\n", path)

		// } else if err == nil && info.IsDir() {
		// 	fmt.Printf("rm: '%s': is a directory")
		// 	return
		// }

		// if info.IsDir() {
		// 	if recursive {
		// 		if err := fs.WalkAndRemove(path); err != nil {
		// 			fmt.Println(err)
		// 			return
		// 		}
		// 		return
		// 	}
		// }

		// if recursive {
		// 	if err := fs.WalkAndRemove(path); err != nil {
		// 		fmt.Println(err)
		// 		return
		// 	}
		// 	return
		// }

		// if info != nil && info.IsDir() {
		// 	if err := os.Remove(path); err != nil {
		// 		fmt.Println(err)
		// 		return
		// 	}
		// } else {
		// 	if err := fs.RemoveWithEmptyEntries(root, path); err != nil {
		// 		fmt.Println(err)
		// 		return
		// 	}
		// 	fmt.Printf("rm: removed '%s'\n", path)
		// }
	},
}

func discoverEncryptionType(fullPath, name string) (encryptor.Type, error) {
	types := encryptor.ValidateFileType(fullPath)

	if len(types) == 0 {
		return -1, fmt.Errorf("error: %s is not in the password vault", name)
	}

	t := types[0]
	if len(types) > 1 {
		fmt.Println("prompting user to choose the type between: ", types)
		panic("TODO: multiple encryption types detected for this name. NOT IMPLEMENTED")
	}

	return t, nil
}

func init() {
	rmCmd.Flags().BoolVarP(&force, "force", "f", false, "You won't be prompted for confirmation")
	rmCmd.Flags().BoolVarP(&recursive, "recursive", "r", false, "Recursive remove")
	rootCmd.AddCommand(rmCmd)
}
