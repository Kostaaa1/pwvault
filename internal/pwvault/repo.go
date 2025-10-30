package pwvault

type Repository interface {
	Upsert(name string, pw []byte) error
	Remove(name string) error
	List() []Data
	Get(name string) *Data
}
