package cmd

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/Kostaaa1/pass/internal/encryptor"
	"github.com/Kostaaa1/pass/internal/pwvault"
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
		name := args[0]
		length := args[1]

		l, _ := strconv.Atoi(length)
		if l == 0 {
			l = 25
		}

		pw, err := generatePassword(l)
		if err != nil {
			fmt.Println(err)
			return
		}

		t, path, err := resolveEncryptorAndPath(name, backend)
		if err != nil {
			fmt.Println(err)
			return
		}

		params := pwvault.InsertParams{
			Path: path,
			Type: t,
			Msg:  pw,
			Opts: encryptor.EncryptOpts{
				Force: force,
				Armor: armor,
			},
		}

		if err := pwvault.Insert(params); err != nil {
			fmt.Println(err)
			return
		}

		fmt.Printf("%sThe generated password for %s%s%s is:\n", bold, underline, name, reset)
		fmt.Printf("%s%s%s%s\n", bold, yellow, pw, reset)
	},
}

func init() {
	generateCmd.Flags().BoolVarP(&noSymbols, "no-symbols", "n", false, "")
	rootCmd.AddCommand(generateCmd)
}
