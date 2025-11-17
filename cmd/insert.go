package cmd

import (
	"errors"
	"fmt"
	"path/filepath"

	"github.com/Kostaaa1/pass/internal/config"
	"github.com/Kostaaa1/pass/internal/crypto"
	"github.com/Kostaaa1/pass/internal/prompt"
	"github.com/Kostaaa1/pass/internal/pwvault"
	"github.com/spf13/cobra"
)

var (
	multiline   bool
	forceInsert bool
	armor       bool
	provider    string
)

type vaultContext struct {
	root     string
	config   *config.Config
	provider crypto.Provider
}

func prepareVault(providerFlag *string) (*vaultContext, error) {
	root, conf := config.Read()

	var encType crypto.Provider
	var err error

	// TODO: bad api
	if providerFlag != nil && *providerFlag != "" {
		encType, err = crypto.ProviderFromString(*providerFlag)
	} else {
		encType, err = crypto.ProviderFromString(conf.DefaultEncryption)
	}

	if err != nil {
		return nil, err
	}

	if encType == -1 {
		return nil, errors.New("failed to get the encryption type")
	}

	return &vaultContext{
		root:     root,
		config:   conf,
		provider: encType,
	}, nil
}

var insertCmd = &cobra.Command{
	Use:   "insert",
	Args:  cobra.MinimumNArgs(1),
	Short: "Usage: pwvault insert [--multiline,-m] [--force,-f] entry-name",
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]

		data, err := prepareVault(&provider)
		if err != nil {
			fmt.Println(err)
			return
		}

		msg, err := collectData(name)
		if err != nil {
			fmt.Println(err)
			return
		}

		params := pwvault.InsertParams{
			Provider: data.provider,
			Path:     filepath.Join(data.root, name+data.provider.FileExt()),
			Msg:      msg,
			Opts: crypto.EncryptOpts{
				Force: force,
				Armor: armor,
			},
		}

		v := pwvault.New(data.config)

		if err := v.Insert(params); err != nil {
			fmt.Println(err)
			return
		}
	},
}

func collectData(name string) ([]byte, error) {
	if multiline {
		return prompt.Multiline(name)
	}
	return prompt.ReadPassword(name)
}

func init() {
	insertCmd.Flags().StringVarP(&provider, "provider", "p", "gpg", "gpg | age | passphrase")
	insertCmd.Flags().BoolVarP(&armor, "armor", "a", false, "")
	insertCmd.Flags().BoolVarP(&multiline, "multiline", "m", false, "")
	insertCmd.Flags().BoolVarP(&forceInsert, "force", "f", false, "")
	rootCmd.AddCommand(insertCmd)
}
