package crypto

// Key deravation function
type KDF struct {
	Memory     uint32 `yaml:"memory"`
	Iterations uint32 `yaml:"iterations"`
	Thread     uint8  `yaml:"threads"`
	SaltLen    uint32 `yaml:"salt_length"`
	KeyLen     uint32 `yaml:"key_length"`
}

type Wrapper struct {
	ID   string      `yaml:"id"`
	Type WrapperType `yaml:"type"`
	Blob string      `yaml:"blob"`
	kdf  *KDF        `yaml:"kdf,omitempty"`
}

type Metadata struct {
	Version    uint64    `yaml:"version"`
	Nonce      string    `yaml:"nonce"`
	Cipher     string    `yaml:"cipher"`
	CipherText string    `yaml:"cipher_text"`
	Wrappers   []Wrapper `yaml:"wrappers,omitempty"`
}

// version: 1
// nonce: "DAKSO!3214901"
// pi: 3.14159
// xmas: true
// french-hens: 3
// calling-birds:
//  - huey
//  - dewey
//  - louie
//  - fred
// xmas-fifth-day:
//  calling-birds: four
//  french-hens: 3
//  golden-rings: 5
//  partridges:
//    count: 1
//    location: "a pear tree"
//  turtle-doves: two
