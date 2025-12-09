package pwvault

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"

	"github.com/Kostaaa1/pass/internal/crypto"
)

type StorageRepository interface {
	Insert(entry *crypto.Entry) error
	Get(name string) error
	Remove(name string) error
}

type Vault struct {
	storage StorageRepository
	OnExist func(name string) bool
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
