package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Kostaaa1/pass/internal/crypto"
	"github.com/Kostaaa1/pass/internal/fs"
	"github.com/Kostaaa1/pass/internal/prompt"
	"github.com/spf13/cobra"
)

var (
	multiline   bool
	forceInsert bool
	armor       bool
	useMaster   bool
	recipients  []string
)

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

		paths := buildEntryPaths(name)
		_, osStatErr := os.Stat(paths.enc)
		if !os.IsNotExist(osStatErr) && !forceInsert {
			if ok := prompt.Confirm(fmt.Sprintf("Entry %s already exists. Overwrite?", name)); !ok {
				return
			}
		}

		plaintext, err := collectTextToEncrypt(name)
		if err != nil {
			fmt.Println(err)
			return
		}

		nonce, ciphertext, err := crypto.EncryptXChaCha20Poly1305(nil, plaintext)
		if err != nil {
			fmt.Println(err)
			return
		}

		fmt.Println(nonce, ciphertext)
	},
}

func createMetadata(nonce, ciphertext []byte) (*crypto.Metadata, error) {
	metadata := &crypto.Metadata{
		Version: 1,
		Cipher:  "xchacha20-poly1305",
		Nonce:   nonce,
		// store .enc path instead
		CipherText: ciphertext,
		Wrappers:   map[crypto.WrapperType]crypto.Wrapper{},
	}

	for _, rec := range recipients {
		t := crypto.TypeGPG
		if strings.HasPrefix(rec, "age") {
			t = crypto.TypeAge
		}
		metadata.AddAsymmetricRecipient(t, rec)
	}

	// handle symmetric
	if useMaster {
		metadata.AddSymmetricRecipient()
		// metadata.Wrappers = append(metadata.Wrappers, crypto.Wrapper{
		// 	Type:      crypto.TypePass,
		// 	CipherKey: ciphertext,
		// })
	}

	metadata.WrapAll()

	return nil, nil
}

type entryPaths struct {
	root string
	dir  string
	name string
	meta string
	enc  string
}

func buildEntryPaths(name string) entryPaths {
	root, err := fs.PersistRootPath()
	if err != nil {
		panic(err)
	}

	dir, file := filepath.Split(name)
	entryDir := filepath.Join(root, dir)

	return entryPaths{
		root: root,
		dir:  entryDir,
		name: file,
		meta: filepath.Join(entryDir, "."+file+".meta.yaml"),
		enc:  filepath.Join(entryDir, file+".enc"),
	}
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
