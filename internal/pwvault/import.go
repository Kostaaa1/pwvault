package pwvault

import (
	"encoding/csv"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/Kostaaa1/pass/internal/crypto"
)

func (v *Vault) ImportEntries(srcPath, root string, t crypto.Provider) error {
	f, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer f.Close()

	ext := filepath.Ext(srcPath)

	switch ext {
	case ".json":
		return importFromJSON(f)
	case ".csv":
		return v.importFromCSV(f, root, t)
	}

	return fmt.Errorf("this format is not supported for imports: %s", srcPath)
}

// Needs to support popular password manager csv formats, like google, 1password, bitwarden etc.
func (v *Vault) importFromCSV(f *os.File, root string, provider crypto.Provider) error {
	r := csv.NewReader(f)

	columns, err := r.Read()
	if err != nil {
		return err
	}

	for {
		rec, err := r.Read()
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}

		var data string
		for i, value := range rec {
			if value != "" {
				data += fmt.Sprintf("%s: %s\n", columns[i], value)
			}
		}

		url := rec[1]
		username := rec[2]

		entryName, err := extractDomain(url)
		if err != nil {
			return err
		}

		entryPath := filepath.Join(root, entryName, username+provider.FileExt())
		fmt.Println(entryPath)
		fmt.Println(data)

		if err := v.Insert(InsertParams{
			Path:     entryPath,
			Provider: provider,
			Msg:      []byte(data),
			Opts:     crypto.EncryptOpts{},
		}); err != nil {
			fmt.Println(err)
		}
	}
}

// used as entry name for imported entries
func extractDomain(u string) (string, error) {
	url, err := url.Parse(u)
	if err != nil {
		return "", err
	}

	parts := strings.Split(url.Host, ".")
	if len(parts) > 1 {
		return parts[len(parts)-2], nil
	}

	return "", fmt.Errorf("couldn't find the domain name for url: %s", url)
}

func importFromJSON(f *os.File) error {
	return nil
}
