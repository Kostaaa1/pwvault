package pwvault

import (
	"os"
	"path/filepath"

	"github.com/Kostaaa1/pass/internal/crypto"
	"github.com/Kostaaa1/pass/internal/fs"
)

type InsertParams struct {
	Provider crypto.Provider
	Path     string
	Msg      []byte
	Opts     crypto.EncryptOpts
}

func (v *Vault) Insert(params InsertParams) error {
	if err := fs.Mkdir(filepath.Dir(params.Path)); err != nil {
		return err
	}

	e := crypto.New(params.Provider, v.config.Recipients)
	if err := e.Encrypt(params.Path, params.Msg, params.Opts); err != nil {
		return err
	}

	if err := os.Chmod(params.Path, 0600); err != nil {
		return err
	}

	return nil
}

// func IsPasswordPwned(pw []byte) (bool, error) {
// 	sum := sha1.Sum(pw)
// 	s := hex.EncodeToString(sum[:])

// 	prefix := strings.ToUpper(s[:5])
// 	suffix := strings.ToUpper(s[5:])
// 	u := fmt.Sprintf("https://api.pwnedpasswords.com/range/%s", prefix)

// 	resp, err := http.Get(u)
// 	if err != nil {
// 		return false, err
// 	}
// 	defer resp.Body.Close()

// 	scanner := bufio.NewScanner(resp.Body)
// 	for scanner.Scan() {
// 		if strings.HasPrefix(scanner.Text(), suffix) {
// 			return true, nil
// 		}
// 	}

// 	return false, nil
// }
