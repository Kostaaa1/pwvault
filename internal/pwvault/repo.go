package pwvault

type Repository interface {
	Insert(name string, pw []byte)
	Remove(name string)
	List() []Data
	Get(name string)
}
