package pwvault

import (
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

func (v *Vault) Insert(name, pw string) {
	v.repo.Insert(name)
}

func (v *Vault) Get(name string) {
	return v.repo.Get(name)
}

func (v *Vault) List() []Data {
	return v.repo.List()
}

func (v *Vault) Remove(name string) {}
