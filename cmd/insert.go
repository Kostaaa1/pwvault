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
	"gopkg.in/yaml.v3"
)

var (
	multiline   bool
	forceInsert bool
	armor       bool

	usePassphrase bool
	recipients    []string
)

var insertCmd = &cobra.Command{
	Use:   "insert",
	Args:  cobra.MinimumNArgs(1),
	Short: "Usage: pwvault insert [--multiline,-m] [--force,-f] entry-name",
	Run: func(cmd *cobra.Command, args []string) {
		// PREP:
		// If this entry already exist - ask for overwrite or overrwite it if --force is provided
		// If it does not exist - check if recipients or passphrase is provided (then create new metadate yaml for this entry)
		// Otherwise - look for default config at root level
		// WORK:
		// generate DEK, random 32 byte slice
		// this DEK will be used in symmetric encryption of the data - xchacha20-poly1305
		// in parallel - encrypt DEK with each of the wrapper, encode it to base64 and store it in metadata yaml
		// can this be done in parallel, is it to expensive? use semaphore to limit the number of working goroutines
		// finally - encrypt the data with DEK and store it in .enc file

		name := args[0]

		paths := buildEntryPaths(name)
		if _, err := os.Stat(paths.enc); !os.IsNotExist(err) && !forceInsert {
			forceInsert = prompt.Confirm(fmt.Sprintf("Entry %s already exists. Overwrite?", name))
			if !forceInsert {
				return
			}
		}

		metadata := new(crypto.Metadata)

		if len(recipients) > 0 || usePassphrase {
			metadata = &crypto.Metadata{
				Version:    1,
				Cipher:     "xchacha20-poly1305",
				Nonce:      "",
				CipherText: "",
				Wrappers:   collectWrappers(),
			}
		} else {
			f, err := os.Open(filepath.Join(paths.root, ".meta.yaml"))
			if err != nil {
				fmt.Println(err)
				return
			}
			defer f.Close()

			if err := yaml.NewDecoder(f).Decode(&metadata); err != nil {
				fmt.Println(err)
				return
			}
		}

		plaintext, err := collectPayload(name)
		if err != nil {
			fmt.Println(err)
			return
		}

		enc, err := crypto.Encrypt(plaintext)
		if err != nil {
			fmt.Println(err)
			return
		}

	},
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
func collectWrappers() []crypto.Wrapper {
	wrappers := []crypto.Wrapper{}

	for _, rec := range recipients {
		t := crypto.TypeGPG

		if strings.HasPrefix(rec, "age") {
			t = crypto.TypeAge
		}

		wrappers = append(wrappers, crypto.Wrapper{
			ID:   rec,
			Type: t,
			Blob: "",
		})
	}

	if usePassphrase {
		wrappers = append(wrappers, crypto.Wrapper{
			ID:   "passphrase",
			Type: crypto.TypePass,
			Blob: "",
		})
	}

	return nil
}

func collectPayload(name string) ([]byte, error) {
	if multiline {
		return prompt.Multiline(name)
	}
	return prompt.ReadPassword(name)
}

func init() {
	insertCmd.Flags().StringArrayVarP(&recipients, "recipients", "r", []string{}, "gpg | age recipients separated by comma for encrypting the entry")
	insertCmd.Flags().BoolVarP(&usePassphrase, "passphrase", "p", false, "passphrase to use for encryption")

	insertCmd.Flags().BoolVarP(&armor, "armor", "a", false, "")
	insertCmd.Flags().BoolVarP(&multiline, "multiline", "m", false, "")
	insertCmd.Flags().BoolVarP(&forceInsert, "force", "f", false, "")
	rootCmd.AddCommand(insertCmd)
}
