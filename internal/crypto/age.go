package crypto

type Age struct {
	recipients []string
	armor      bool
}

func newAgecrypto(recipients []string) crypto {
	return &Age{recipients: recipients}
}

func (r *Age) Encrypt(dstPath string, msg []byte, params EncryptOpts) error {
	return nil
}

func (e *Age) Decrypt(path string) ([]byte, error) {
	return nil, nil
}
