package cmd

import (
	"fmt"
	"os"

	"github.com/Kostaaa1/pass/internal/crypto"
	"github.com/Kostaaa1/pass/internal/fs"
	"github.com/Kostaaa1/pass/internal/prompt"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

// TODO: avoid global state for flags - they make testing difficult. use cobras local flags pattern
// TODO: Add input validation - path traversal attacks are possible, empty etry names are allowed
// TODO: Write temp files -> rename atomically. transaction pattern - if one of 2 writes fails, it results with incosistent state.
// TODO: add support for stdin password piping
// Add password validation
// TODO: fix error handling, think about the errors and stay consistent wit them.
// TODO: add dry-run mode. print all actions that would occur for running command
// TODO: Maybe add timeout for DEK encryptors (age, gpg)
var (
	multiline   bool
	forceInsert bool
	armor       bool
	useMaster   bool
	recipients  []string
	// supress
	quiet bool
)

func insertErrWrap(err error) error {
	return fmt.Errorf("insert failed: %w", err)
}

var insertCmd = &cobra.Command{
	Use:   "insert",
	Args:  cobra.MinimumNArgs(1),
	Short: "Usage: pwvault insert [--multiline,-m] [--force,-f] entry-name",
	Run: func(cmd *cobra.Command, args []string) {
		// PREP:
		// Get paths for the name
		// if there is an entry with this name, ask for overwrite
		// Collect data to encrypt
		// Generate DEK and encrypt the data.
		// Collect Cipher text and nonce
		// open the file if it exists and decode it as yaml - just read the version from it
		// create new metadata, use version from the file
		// for each wrapper - encrypt the cipher DEK and overwrite the metadata struct
		// create 2 files for this entry, .enc (message ciphertext) and .meta.yaml (holds base metadata nad wrappers that can decrypt it)
		name := args[0]
		paths, err := buildEntryPaths(name)
		if err != nil {
			insertErrWrap(err)
			return
		}

		// check if cipher file already exists
		if _, err := os.Stat(paths.enc); !os.IsNotExist(err) && !forceInsert {
			if ok := prompt.Confirm(fmt.Sprintf("Entry %s already exists. Overwrite?", name)); !ok {
				return nil
			}
		}

		// if no flag recipients (master, recipients), read metadata from root (which must not be deleted)
		var globalMeta *crypto.Metadata
		if len(recipients) == 0 && !useMaster {
			md, err := fs.ReadGlobalMetadata()
			if err != nil {
				insertErrWrap(err)
				return
			}
			globalMeta = md
		}

		// get the plaintext data to encrypt
		plaintext, err := collectTextToEncrypt(name)
		if err != nil {
			fmt.Println(err)
			insertErrWrap(err)
			return
		}

		dek, err := crypto.GenerateXChaChaKey()
		if err != nil {
			insertErrWrap(err)
			return
		}

		// cipher text needs to be written to .enc file
		// nonce is being used in metadata
		nonce, ciphertext, err := crypto.EncryptXChaCha20Poly1305(dek, plaintext)
		if err != nil {
			insertErrWrap(err)
			return
		}

		metadata, err := buildMetadata(globalMeta, nonce, dek[:], paths.enc, name)
		if err != nil {
			insertErrWrap(err)
			return
		}

		b, err := yaml.Marshal(metadata)
		if err != nil {
			insertErrWrap(err)
			return
		}

		if err := fs.WriteFile(paths.meta, b); err != nil {
			insertErrWrap(err)
			return
		}

		if err := fs.WriteFile(paths.enc, ciphertext); err != nil {
			insertErrWrap(err)
			return
		}
	},
}

func buildMetadata(globalMeta *crypto.Metadata, nonce, dek []byte, encPath, name string) (md *crypto.Metadata, err error) {
	metadata := crypto.NewMetadata(nonce, encPath)

	if globalMeta != nil {
		metadata.SetWrappers(globalMeta.Wrappers)
	}

	for _, rec := range recipients {
		t, err := crypto.DiscoverBackendType(&rec)
		if err != nil {
			return nil, err
		}
		metadata.AddRecipient(t, rec)
	}

	if useMaster {
		hash, err := prompt.ReadMasterPassword(name)
		if err != nil {
			return nil, err
		}
		metadata.AddRecipient("passphrase", hash)
	}

	if err := metadata.WrapAll(dek); err != nil {
		return nil, err
	}

	return metadata, nil
}

// used if recipients or passphrase are provided via flags
func collectTextToEncrypt(name string) ([]byte, error) {
	if multiline {
		return prompt.Multiline(name)
	}
	return prompt.ReadPassword(name)
}

func init() {
	insertCmd.Flags().StringArrayVarP(&recipients, "recipients", "r", []string{}, "gpg | age recipients separated by comma for encrypting the entry")
	insertCmd.Flags().BoolVar(&useMaster, "master", false, "passphrase to use for encryption")
	insertCmd.Flags().BoolVarP(&armor, "armor", "a", false, "")
	insertCmd.Flags().BoolVarP(&multiline, "multiline", "m", false, "")
	insertCmd.Flags().BoolVarP(&forceInsert, "force", "f", false, "")
	rootCmd.AddCommand(insertCmd)
}
