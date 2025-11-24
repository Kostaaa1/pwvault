package pwvault

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/Kostaaa1/pass/internal/crypto"
)

var (
	normalizeRegex            = regexp.MustCompile(`[^a-z0-9]+`)
	ErrUsernameHeaderNotFound = errors.New("username CSV header not found")
	ErrNameHeaderNotFound     = errors.New("neither name nor url CSV header found")
	ErrEmptyUsername          = errors.New("username value is empty")
)

func (v *Vault) Import(srcPath, dstPath string, p crypto.Wrapper) error {
	// f, err := os.Open(srcPath)
	// if err != nil {
	// 	return err
	// }
	// defer f.Close()

	// ext := filepath.Ext(srcPath)

	// switch ext {
	// case ".csv":
	// 	return importFromCSV(f, dstPath, p.FileExt(), func(entryPath, data string) {
	// 		// TODO: PREVENT SILENT OVERRWRITES ON COLLISION.
	// 		// If force flag is provdied then overwrite
	// 		// Otherwise, print to stdout message which imports failed
	// 		if err := v.Insert(InsertParams{
	// 			Path:     entryPath,
	// 			Provider: p,
	// 			Msg:      []byte(data),
	// 			Opts:     crypto.EncryptOpts{},
	// 		}); err != nil {
	// 			fmt.Println(err)
	// 		}
	// 	})
	// }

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

	headerIDs, err := filterRequiredHeaderID(headers)
	if err != nil {
		return err
	}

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

		entryPath, err := buildEntryPath(dstPath, ext, row, headerIDs)
		if err != nil {
			return err
		}

		var data strings.Builder
		for id, value := range row {
			if value == "" {
				continue
			}
			data.WriteString(fmt.Sprintf("%s: %s\n", headers[id], value))
		}

		if fn != nil {
			fn(entryPath, data.String())
		}
	}
}

func extractHostname(raw string) string {
	raw = strings.TrimSpace(raw)
	raw = strings.ToLower(raw)

	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}

	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}

	host := u.Hostname()

	parts := strings.Split(host, ".")
	if len(parts) >= 2 {
		return parts[len(parts)-2]
	}

	return host
}

func buildEntryPath(dstPath, ext string, row []string, headerIds map[string]int) (string, error) {
	username := row[headerIds["username"]]
	if username == "" {
		return "", ErrEmptyUsername
	}

	rowName := row[headerIds["name"]]
	rowUrl := row[headerIds["url"]]

	var dirname string
	if rowName != "" {
		dirname = extractHostname(rowName)
	}

	if rowUrl != "" && dirname == "" {
		u, err := url.Parse(rowUrl)
		if err != nil {
			return "", err
		}
		dirname = extractHostname(u.Hostname())
	}

	if dirname == "" {
		dirname = "unknown"
	}

	return filepath.Join(dstPath, dirname, username+ext), nil
}

func normalizeCSVHeader(h string) string {
	h = strings.TrimSpace(h)
	h = strings.TrimPrefix(h, "\uFEFF")
	h = strings.ToLower(h)
	return normalizeRegex.ReplaceAllString(h, "")
}

// Find header indexes from arbitrary csv that are required to be used for building up the path that will hold the arbritrary data from csv.
// TODO: This could probably be impproved by just fuzzy matching the headers to find the indexes!
func filterRequiredHeaderID(headers []string) (map[string]int, error) {
	matchHeaders := map[string][]string{
		"name":     {"name", "title"},
		"url":      {"url", "website", "uri", "loginuri"},
		"username": {"username", "user", "loginusername"},
		// "password": {"password", "loginpassword", "pw", "pass"},
		// "note":     {"note", "extra"},
	}

	headerIDs := make(map[string]int)

	for key, matches := range matchHeaders {
	Outer:
		for _, match := range matches {
			for i, h := range headers {
				normalized := normalizeCSVHeader(h)
				if match == normalized || strings.Contains(normalized, match) {
					headerIDs[key] = i
					continue Outer
				}
			}
		}
	}

	_, ok := headerIDs["username"]
	if !ok {
		return nil, ErrUsernameHeaderNotFound
	}

	_, nameOK := headerIDs["name"]
	_, urlOK := headerIDs["url"]
	if !nameOK && !urlOK {
		return nil, ErrNameHeaderNotFound
	}

	return headerIDs, nil
}
