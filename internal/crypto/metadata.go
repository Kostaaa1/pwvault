package crypto

// Key derivation function
type KDF struct {
	Memory     uint32 `yaml:"memory"`
	Iterations uint32 `yaml:"iterations"`
	Thread     uint8  `yaml:"threads"`
	SaltLen    uint32 `yaml:"salt_length"`
	KeyLen     uint32 `yaml:"key_length"`
}

type Wrapper struct {
	Type          WrapperType `yaml:"type"`
	EncryptedText string      `yaml:"encrypted_text"`
	KDF           *KDF        `yaml:"kdf,omitempty"`
	Recipients    []string
}

type Metadata struct {
	Version    uint64    `yaml:"version"`
	Nonce      string    `yaml:"nonce"`
	Cipher     string    `yaml:"cipher"`
	CipherText string    `yaml:"cipher_text"`
	Wrappers   []Wrapper `yaml:"wrappers,omitempty"`
}

// func (w *Wrapper) Encryptor() (crypto, error) {
// 	var e crypto
// 	switch w.Type {
// 	case TypeGPG:
// 		e = &gpg{}
// 	case TypeAge:
// 		e = &age{}
// 	case TypePass:
// 	default:
// 		return nil, errors.New("invalid wrapper type")
// 	}
// 	return e, nil
// }
