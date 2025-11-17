package pwvault

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"net/url"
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
			if value == "" {
				continue
			}
			data += fmt.Sprintf("%s: %s\n", columns[i], value)
		}

		service, username, err := extractUserAndServiceName(rec)
		if err != nil {
			return err
		}

		entryPath := filepath.Join(dstPath, service, username+provider.FileExt())
		fmt.Println(entryPath)
		fmt.Println(data)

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

func extractUserAndServiceName(values []string) (service string, user string, err error) {
	for _, value := range values {
		if strings.HasPrefix(value, "http") {
			url, _ := url.Parse(value)
			parts := strings.Split(url.Host, ".")
			if len(parts) > 1 {
				service = parts[len(parts)-2]
			}
		}
		if strings.Contains(value, "@") {
			user = value
		}
	}

	if user == "" && service == "" {
		return "", "", errors.New("entry name not found from values")
	}

	return service, user, nil
}
