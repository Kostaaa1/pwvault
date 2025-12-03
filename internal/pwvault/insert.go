package pwvault

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"
)

func (v *Vault) Insert(name string) error {
	return nil
}

func IsPasswordPwned(sum [20]byte) (bool, error) {
	// sum := sha1.Sum(pw)
	s := hex.EncodeToString(sum[:])

	prefix := strings.ToUpper(s[:5])
	suffix := strings.ToUpper(s[5:])
	u := fmt.Sprintf("https://api.pwnedpasswords.com/range/%s", prefix)

	resp, err := http.Get(u)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		if strings.HasPrefix(scanner.Text(), suffix) {
			return true, nil
		}
	}

	return false, nil
}
