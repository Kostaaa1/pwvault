package config

type Symmetric struct {
	KDF  string `json:"kdf,omitempty"`
	Salt string `json:"salt,omitempty"`
}

type Asymmetric struct {
	GPG []string `json:"gpg,omitempty"`
	Age []string `json:"age,omitempty"`
}

type Secrets struct {
	Symmetric
	Asymmetric
}

type Config struct {
	DefaultEncryption string `json:"default_encryption"`
	Secrets
}
