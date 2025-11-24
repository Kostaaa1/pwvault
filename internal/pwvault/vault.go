package pwvault

import (
	"github.com/Kostaaa1/pass/internal/crypto"
)

type Vault struct {
	config *crypto.Metadata
}

// func New(conf *config.Config) *Vault {
// 	return &Vault{config: conf}
// }
