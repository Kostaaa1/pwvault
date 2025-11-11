package pwvault

import (
	"fmt"

	"github.com/Kostaaa1/pass/internal/config"
	"github.com/Kostaaa1/pass/internal/encryptor"
)

func Init(c *config.Config) error {
	if _, err := config.Init(nil, c); err != nil {
		return fmt.Errorf("failed to initialize the config: %w\nn", err)
	}
	fmt.Println("Password vault initialized")
	return nil
}

func discoverEncryptionType(fullPath, name string) (encryptor.Type, error) {
	types := encryptor.ValidateFileType(fullPath)

	if len(types) == 0 {
		return -1, fmt.Errorf("error: %s is not in the password vault", name)
	}

	t := types[0]

	if len(types) > 1 {
		fmt.Println("prompting user to choose the type between: ", types)
		panic("TODO: multiple encryption types detected for this name. NOT IMPLEMENTED")
	}

	return t, nil
}
