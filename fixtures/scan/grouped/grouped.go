package grouped

// Multiple type declarations grouped in a single parenthesized block.
type (
	A interface {
		Foo()
	}
	B struct{ N int }
	C interface {
		Bar() string
	}
)
