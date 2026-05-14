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
