package crypto

type PassRecipient struct {
	Hash []byte `yaml:"hash"`
	Salt []byte `yaml:"salt"`
}

type Recipient struct {
	ID   *string        `yaml:"id,omitempty"`
	Pass *PassRecipient `yaml:"pass,omitempty"`
}

type Wrapper struct {
	// cipher that can be read by recipients
	CipherKey  []byte      `yaml:"cipher_key"`
	Recipients []Recipient `yaml:"recipients"`
}

type Metadata struct {
	Version uint64 `yaml:"version"`
	// DEK nonce - decryption
	Nonce []byte `yaml:"nonce"`
	// crypto algorithm that is being used for encrypting the DEK
	Cipher string `yaml:"cipher"`
	// location of the ciphertext
	CipherText []byte `yaml:"cipher_text"`
	// wrappers that can encrypt/decrypt thekey
	Wrappers map[WrapperType]Wrapper `yaml:"wrappers,omitempty"`
}

func (m *Metadata) AddAsymmetricRecipient(t WrapperType, id string) {
	w := m.Wrappers[t]
	w.Recipients = append(w.Recipients, Recipient{
		ID: &id,
	})
}

func (m *Metadata) AddSymmetricRecipient() {
	// w := m.Wrappers[t]
	// w.Recipients = append(w.Recipients, Recipient{
	// 	ID:   nil,
	// 	Pass: &PassRecipient{},
	// })
}

func (m *Metadata) WrapAll() error {
	// process recipients concurrently
	// implement worker pool
	// work - based on type, get the encryptor, encrypt the message (DEK in this case), adjust the Wrapper

	for t, wrapper := range m.Wrappers {
	}

	return nil
}
