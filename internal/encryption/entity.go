package encryption

type Type int

const (
	GPG Type = iota
	Passphrase
	Age
)

type Encryptor interface {
	Encrypt(plainText string) []byte
	Decrypt(cipherTest string) []byte
}
