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

func (v *Vault) Import(srcPath, dstPath string, p crypto.Provider) error {
	f, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer f.Close()

	ext := filepath.Ext(srcPath)

	switch ext {
	case ".csv":
		return importFromCSV(f, dstPath, p.FileExt(), func(entryPath, data string) {
			fmt.Println(entryPath, data)

			// TODO: PREVENT SILENT OVERRWRITES ON COLLISION.
			// If force flag is provdied then overwrite
			// Otherwise, print to stdout message which imports failed

			// if err := v.Insert(InsertParams{
			// 	Path:     entryPath,
			// 	Provider: p,
			// 	Msg:      []byte(data),
			// 	Opts:     crypto.EncryptOpts{},
			// }); err != nil {
			// 	fmt.Println(err)
			// }
		})
	}

	return fmt.Errorf("this format is not supported for imports: %s", srcPath)
}

func importFromCSV(
	reader io.Reader,
	dstPath string,
	ext string,
	fn func(entryPath, data string),
) error {
	r := csv.NewReader(reader)

	headers, err := r.Read()
	if err != nil {
		return err
	}

	columnIDs := filterRequiredHeaderID(headers)

	for {
		row, err := r.Read()
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}

		if len(row) == 0 {
			continue
		}

		entryPath, err := buildEntryPath(dstPath, columnIDs)
		if err != nil {
			return err
		}

		var data string
		for id, value := range row {
			if value == "" {
				continue
			}
			data += fmt.Sprintf("%s: %s\n", headers[id], value)
		}

		if fn != nil {
			fn(entryPath, data)
		}
	}
}

func buildEntryPath(dstPath string, row []string, columnIds map[string]int) (string, error) {
	usernameID, ok := columnIds["username"]
	if !ok {
	}
	nameID, ok := columnIds["name"]
	if !ok {
	}
	urlID, ok := columnIds["url"]
	if !ok {
	}

	username := row[usernameID]

	dirName, err := extractEntryName(row[nameID], row[urlID])
	if err != nil {
		return "", err
	}

	return filepath.Join(dstPath, dirName, username+ext), nil
}

func extractEntryName(name, u string) (string, error) {
	if name == "" && u == "" {
		return "", errors.New("failed to extract dir name")
	}

	extract := func(s string) string {
		parts := strings.Split(s, ".")
		if len(parts) == 0 {
			return ""
		}
		if len(parts) > 2 {
			return parts[1]
		}
		return parts[0]
	}

	var dirName string
	if name != "" {
		dirName = extract(name)
	}

	if u != "" && dirName == "" {
		url, err := url.Parse(u)
		if err != nil {
			return "", fmt.Errorf("failed to parse the URL for %s", u)
		}
		dirName = extract(url.Host)
	}

	return dirName, nil
}

func normalizeHeader(h string) string {
	h = strings.ToLower(strings.TrimSpace(h))
	parts := strings.Split(h, "_")
	return strings.Join(parts, "")
}

// Find header indexes from arbitrary csv that are required to be used for building up the path that will hold the arbritrary data from csv.
// TODO: This could probably be impproved by just fuzzy matching the headers to find the indexes!
func filterRequiredHeaderID(headers []string) map[string]int {
	matchHeaders := map[string][]string{
		"name":     {"name", "title"},
		"url":      {"url", "website", "uri", "loginuri"},
		"username": {"name", "loginusername", "username", "user"},
		// "password": {"password", "loginpassword", "pw", "pass"},
		// "note":     {"note", "extra"},
	}

	required := make(map[string]int)

	for key, matches := range matchHeaders {
	outer:
		for _, match := range matches {
			for i, h := range headers {
				normalized := normalizeHeader(h)
				if match == normalized || strings.HasPrefix(normalized, match) {
					required[key] = i
					continue outer
				}
			}
		}
	}

	return required
}
