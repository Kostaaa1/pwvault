package cmd

import (
	"fmt"
	"math/rand"

	"github.com/spf13/cobra"
)

const (
	underline = "\033[4m"
	bold      = "\033[1m"
	reset     = "\033[0m"
	yellow    = "\033[0;93m"
)

var (
	noSymbols bool
)

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890-=!@#$%^&*()_+{}[];':?/>.<,"

func generatePassword(length int) ([]byte, error) {
	pw := make([]byte, length)
	for i := range length {
		randInt := rand.Intn(len(charset))
		pw[i] = charset[randInt]
	}
	return pw, nil
}

var generateCmd = &cobra.Command{
	Use:   "generate",
	Short: "Usage: pwvault generate [--no-symbols, -n] [--copy,-c] [--force,-f] entry-name pass-length",
	Args:  cobra.MinimumNArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("called generate", args)

		// name := args[0]
		// length := args[1]

		// l, _ := strconv.Atoi(length)
		// if l == 0 {
		// 	l = 25
		// }

		// pw, err := generatePassword(l)
		// if err != nil {
		// 	fmt.Println(err)
		// 	return
		// }

		// data, err := prepareVault(nil)
		// if err != nil {
		// 	fmt.Println(err)
		// 	return
		// }

		// params := pwvault.InsertParams{
		// 	Path:     filepath.Join(data.root, name+data.provider.FileExt()),
		// 	Provider: data.provider,
		// 	Msg:      pw,
		// 	Opts: crypto.EncryptOpts{
		// 		Force: force,
		// 		Armor: armor,
		// 	},
		// }

		// v := pwvault.New(data.config)
		// if err := v.Insert(params); err != nil {
		// 	fmt.Println(err)
		// 	return
		// }

		// fmt.Printf("%sThe generated password for %s%s%s is:\n", bold, underline, name, reset)
		// fmt.Printf("%s%s%s%s\n", bold, yellow, pw, reset)
	},
}

func init() {
	generateCmd.Flags().BoolVarP(&noSymbols, "no-symbols", "n", false, "")
	rootCmd.AddCommand(generateCmd)
}
