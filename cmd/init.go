package cmd

// Admin recipients (they can readeverything) :
//  - Aleksandar,
//  - Mirko )
// Employees:
//  - Kosta - age
//  - Alisija - age
//  - Slavko - gpg
//  - Boban - passphrase

// Need to aggregate recipients from child to parent config to ensure that admin can read everything

// .pwvault
// 	* config with admin recipients (they can decrypt everything)
//  * specific user data - private keys etc
//	 Analytics
//	  - Hubstaff
//	  - Plausible
//	 Marketing
//    * config file at dir level that holds all wrapper who can read the entries
//    * For example - Alisija, Boban are in marketing department, so they can read passwors
//	  Tenant1
//	  * config file at dir level that holds all wrappers - who can read the entries in dir
//	  - Twitter -> Entries should not hold the wrappers, hold only necessary decryption metadata, ciphertext
//	  - Facebook -> Entries should not hold the wrappers, hold only necessary decryption metadata, ciphertext
//	  Tenant2
//	  - Twitter
//	  - Facebook

import (
	"fmt"

	"github.com/spf13/cobra"
)

type initCommandFlags struct {
	recipients []string
}

func getInitCommandFlags(cmd *cobra.Command) (*initCommandFlags, error) {
	recipients, err := cmd.Flags().GetStringArray("recipients")
	if err != nil {
		return nil, err
	}
	return &initCommandFlags{
		recipients: recipients,
	}, nil
}

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("init called", args)

		// flags, err := getInitCommandFlags(cmd)
		// if err != nil {
		// 	log.Println(err)
		// 	return
		// }

		// conf := &pwvault.Config{
		// 	DefaultRecipients: flags.recipients,
		// 	CreatedAt:         time.Now(),
		// }

		// create vault config at root level
		// accept recipients - create wrappers in vault entry
		// create user config - holds users

		// c := &config.Config{
		// 	DefaultEncryption: "",
		// 	Recipients: config.Recipients{
		// 		Symmetric:  config.Symmetric{},
		// 		Asymmetric: config.Asymmetric{},
		// 	},
		// }

		// if _, err := config.Init(nil, c); err != nil {
		// 	fmt.Println("failed to initialize the config: %w\nn", err)
		// 	return
		// }

		fmt.Println("Password vault initialized")
	},
}

func init() {
	// rootCmd.Flags().StringArrayVar(&gpg, "gpg", []string{}, "GPG key IDs or fingerprints to save and use for encryption (repeat --gpg for multiple keys)")
	// rootCmd.Flags().StringArrayVar(&age, "age", []string{}, "")
	// rootCmd.Flags().StringVarP(&passphrase, "passphrase", "p", "", "master password phrase for decrypting the passwords")
	rootCmd.AddCommand(initCmd)
}
