package pwvault

import (
	"github.com/Kostaaa1/pass/internal/encryptor"
)

type InsertParams struct {
	name      string
	backend   encryptor.Type
	pw        []byte
	multiline bool
	force     bool
	armor     bool
}
