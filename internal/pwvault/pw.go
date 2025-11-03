package pwvault

type HashConfig struct {
	memory      uint32
	iterations  uint32
	parallelism uint8
	saltLen     uint32
	keyLen      uint32
}

func defaultOWASPConfig() *HashConfig {
	return &HashConfig{
		memory:      19 * 1024 * 1024,
		iterations:  2,
		parallelism: 1,
		saltLen:     16,
		keyLen:      32,
	}
}
