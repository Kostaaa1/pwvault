package cmd

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/Kostaaa1/pass/internal/crypto"
	"github.com/Kostaaa1/pass/internal/fs"
	"github.com/Kostaaa1/pass/internal/prompt"
	"github.com/spf13/cobra"
	"golang.org/x/term"
	"gopkg.in/yaml.v3"
)

type insertCommandFlags struct {
	recipients []string
	multiline  bool
	master     bool
	armor      bool
	echo       bool
	force      bool
	copy       bool
}

func getInsertCommandFlags(cmd *cobra.Command) (*insertCommandFlags, error) {
	recipients, err := cmd.Flags().GetStringArray("recipients")
	if err != nil {
		return nil, err
	}
	master, err := cmd.Flags().GetBool("master")
	if err != nil {
		return nil, err
	}
	echo, err := cmd.Flags().GetBool("echo")
	if err != nil {
		return nil, err
	}
	multiline, err := cmd.Flags().GetBool("multiline")
	if err != nil {
		return nil, err
	}
	armor, err := cmd.Flags().GetBool("armor")
	if err != nil {
		return nil, err
	}
	copy, err := cmd.Flags().GetBool("copy")
	if err != nil {
		return nil, err
	}
	return &insertCommandFlags{
		recipients,
		multiline,
		master,
		armor,
		echo,
		force,
		copy,
	}, nil
}

var (
	errNoRecipients = errors.New("failed to find any recipients. provide them via --recipient/--master flag or add global.meta.yaml via init command")
)

// [DONE] TODO: avoid global state for flags - they make testing difficult. use cobras local flags pattern
// [DONE] TODO: Write temp files -> rename atomically. transaction pattern - if one of 2 writes fails, it results with incosistent state.
// TODO: Add input validation - path traversal attacks are possible, empty etry names are allowed
// [DONE] TODO: add support for stdin password piping
// Add password validation. some simple rules at first
// TODO: fix error handling, think about the errors and stay consistent wit them.
// TODO: add dry-run mode. print all actions that would occur for running command
// TODO: Maybe add timeout for DEK encryptors (age, gpg)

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

		f, err := getInsertCommandFlags(cmd)
		if err != nil {
			fmt.Println(err)
			return
		}
		name := args[0]

		paths, err := buildPathsForEntry(name)
		if err != nil {
			log.Println(err)
			return
		}

		// if no flag recipients (master, recipients), read metadata from root (which must not be deleted)
		var globalMeta *crypto.Metadata
		if len(f.recipients) == 0 && !f.master {
			if globalMeta, err = fs.ReadGlobalMetadata(); err != nil {
				if os.IsNotExist(err) {
					log.Println(errNoRecipients)
					return
				}
				log.Println(err)
				return
			}
		}

		// get the plaintext data to encrypt
		plaintext, err := collectTextToEncrypt(name, f.multiline)
		if err != nil {
			log.Println(err)
			return
		}

		// check if cipher file already exists
		if _, err := os.Stat(paths.enc); !os.IsNotExist(err) && !f.force {
			answer, err := prompt.Confirm(fmt.Sprintf("Entry %s already exists. Overwrite?", name))
			if err != nil {
				log.Println(err)
				return
			}
			if !answer {
				return
			}
		}

		dek, err := crypto.GenerateXChaChaKey()
		if err != nil {
			log.Println(err)
			return
		}

		// cipher text needs to be written to .enc file
		// nonce is being used in metadata
		nonce, ciphertext, err := crypto.EncryptXChaCha20Poly1305(dek, plaintext)
		if err != nil {
			log.Println(err)
			return
		}

		metadata, err := buildMetadata(globalMeta, f.recipients, f.master, nonce, dek[:], name)
		if err != nil {
			log.Println(err)
			return
		}

		// implement different serializers for metadata - gob, cbor
		yamlMetadata, err := yaml.Marshal(metadata)
		if err != nil {
			log.Println(err)
			return
		}

		if err := fs.WriteFile(paths.meta, yamlMetadata); err != nil {
			log.Println(err)
			return
		}
		if err := fs.WriteFile(paths.enc, ciphertext); err != nil {
			log.Println(err)
			return
		}
	},
}

// refactor
func buildMetadata(
	globalMeta *crypto.Metadata,
	recipients []string,
	master bool,
	nonce []byte,
	dek []byte,
	name string,
) (md *crypto.Metadata, err error) {
	metadata := crypto.NewMetadata(nonce)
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

	if master {
		pw, err := prompt.ReadPassword(name)
		if err != nil {
			return nil, err
		}

		p := crypto.Argon2Params()

		hash, err := crypto.GeneratePasswordHash(pw, &p)
		if err != nil {
			return nil, err
		}

		// TODO: remove hardcoded string
		metadata.AddRecipient("passphrase", hash)
	}

	if err := metadata.WrapAll(dek); err != nil {
		return nil, err
	}

	return metadata, nil
}

func collectTextToEncrypt(name string, multiline bool) ([]byte, error) {
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		b, err := io.ReadAll(os.Stdin)
		if err != nil {
			return nil, err
		}
		if len(b) > 0 {
			return bytes.TrimSpace(b), nil
		}
	}

	if multiline {
		return prompt.Multiline(name)
	}

	return prompt.ReadPassword(name)
}

func init() {
	insertCmd.Flags().StringArrayP("recipients", "r", []string{}, "gpg | age recipients separated by comma for encrypting the entry")
	insertCmd.Flags().Bool("master", false, "passphrase to use for encryption")
	insertCmd.Flags().BoolP("armor", "a", false, "")
	insertCmd.Flags().BoolP("echo", "e", false, "shows password characters")
	insertCmd.Flags().BoolP("copy", "c", false, "copy password to clipboard")
	insertCmd.Flags().BoolP("multiline", "m", false, "")
	insertCmd.Flags().BoolP("force", "f", false, "")
	rootCmd.AddCommand(insertCmd)
}
