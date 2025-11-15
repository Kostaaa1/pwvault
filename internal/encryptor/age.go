package encryptor

type Age struct {
	recipients []string
	armor      bool
}

func newAgeEncryptor(recipients []string) Encryptor {
	return &Age{recipients: recipients}
}

func (r *Age) Encrypt(dstPath string, msg []byte, params EncryptOpts) error {
	return nil
}

func (e *Age) Decrypt(path string) ([]byte, error) {
	return nil, nil
}
