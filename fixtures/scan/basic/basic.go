package basic

// Reader is a single-method interface.
type Reader interface {
	Read(p []byte) (int, error)
}

// Writer has two methods.
type Writer interface {
	Write(p []byte) (int, error)
	Close() error
}

// NotAnInterface is a struct, must be ignored.
type NotAnInterface struct {
	X int
}

// Empty interface.
type Empty interface{}

// HasEmbed mixes an embedded interface with a method declaration.
// The scanner should report Bar as a method but not the embedded Reader.
type HasEmbed interface {
	Reader
	Bar() int
}
