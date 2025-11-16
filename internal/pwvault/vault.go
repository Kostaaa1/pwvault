package pwvault

import "github.com/Kostaaa1/pass/internal/config"

type Vault struct {
	config *config.Config
}

func New(conf *config.Config) *Vault {
	return &Vault{config: conf}
}
