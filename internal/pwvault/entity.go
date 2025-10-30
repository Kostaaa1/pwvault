package pwvault

import (
	"fmt"
	"log"
)

type Data struct {
	Name string `json:"name"`
	Hash []byte `json:"hash"`
}

type Vault struct {
	repo Repository
	log  *log.Logger
}

func New(r Repository, l *log.Logger) *Vault {
	return &Vault{repo: r, log: l}
}

func (v *Vault) GeneratePaswordAndUpsert(name string, keyLen uint32) (*Data, error) {
	randPw, err := generateRandBytes(keyLen)
	if err != nil {
		return nil, fmt.Errorf("failed to generate random bytes for password")
	}

	return v.Upsert(name, randPw)
}

func (v *Vault) UpsertWithHash(name, pw string) (*Data, error) {
	pwHash, err := generateFromPassword(pw, nil)
	if err != nil {
		return nil, err
	}

	return v.Upsert(name, pwHash)
}

func (v *Vault) Upsert(name string, pw []byte) (*Data, error) {
	v.log.Println("debug: ", string(pw))

	if err := v.repo.Upsert(name, pw); err != nil {
		return nil, err
	}

	v.log.Printf("The generated password to %s is:\n%s\n", name, string(pw))
	return &Data{name, pw}, nil
}

func (v *Vault) Get(name string) {
	// return v.repo.Get(name)
}

func (v *Vault) List() []Data {
	return v.repo.List()
}

func (v *Vault) Remove(name string) {}
