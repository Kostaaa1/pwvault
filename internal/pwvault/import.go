package pwvault

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/Kostaaa1/pass/internal/crypto"
)

// func init() {
// }

func (v *Vault) Import(srcPath, dstPath string, t crypto.Provider) error {
	f, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer f.Close()

	ext := filepath.Ext(srcPath)

	switch ext {
	case ".csv":
		return v.importFromCSV(f, dstPath, t)
	}

	return fmt.Errorf("this format is not supported for imports: %s", srcPath)
}

func (v *Vault) importFromCSV(f *os.File, dstPath string, provider crypto.Provider) error {
	r := csv.NewReader(f)

	headers, err := r.Read()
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
			if value == "" {
				continue
			}
			data += fmt.Sprintf("%s: %s\n", headers[i], value)
		}

		// entryPath := filepath.Join(dstPath, service, username+provider.FileExt())
		// fmt.Println(entryPath)
		// fmt.Println(data)

		// if err := v.Insert(InsertParams{
		// 	Path:     entryPath,
		// 	Provider: provider,
		// 	Msg:      []byte(data),
		// 	Opts:     crypto.EncryptOpts{},
		// }); err != nil {
		// 	fmt.Println(err)
		// }
	}
}

func detectColumns(headers, values []string) {
	if len(headers) != len(values) {
		return
	}

	normalize := func(header string) string {
		header = strings.ToLower(header)
		parts := strings.Split(header, "_")
		return strings.Join(parts, "")
	}

	matches := map[string][]string{
		"name":     {"name", "title"},
		"url":      {"url", "website", "uri"},
		"username": {"name", "loginusername", "username", "user"},
		"password": {"password", "loginpassword", "pw", "pass"},
		"note":     {"note", "extra"},
	}

	for _, header := range headers {
		header = normalize(header)

		for key, values := range matches {
			if key == header {
				// found
			}

			for _, value := range values {
				if value == header || strings.HasPrefix(value, header) {
					// found
				}
			}
		}
	}
}
