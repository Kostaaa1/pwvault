package main

import (
	"bytes"
	"fmt"

	"github.com/Kostaaa1/pass/internal/crypto"
)

func main() {
	// cmd.Execute()
	enc := crypto.GPG{}

	out := new(bytes.Buffer)

	r := []string{"5A6F32A42933AAAE588B826E4177382B40471E60"}
	msg := []byte("Hello world")

	if err := enc.Encrypt(out, r, msg, crypto.EncryptOpts{Armor: true}); err != nil {
		panic(err)
	}

	data, err := enc.Decrypt(out)
	if err != nil {
		panic(err)
	}

	fmt.Println(string(data))
}
