// Package scan performs a cheap syntactic scan of a Go source file to find
// interface type declarations. It does no type checking — that's deferred to
// codeLens/resolve where we load packages lazily.
package scan

import (
	"go/ast"
	"go/parser"
	"go/token"
)

// Position is a zero-indexed line/character pair, matching LSP conventions.
// Character is currently a UTF-8 byte offset within the line; that's wrong for
// non-ASCII identifiers under the LSP spec (which mandates UTF-16 code units),
// but Go identifiers are ASCII in practice. Revisit if a real-world fixture
// proves otherwise.
type Position struct {
	Line, Character int
}

// Range is a half-open [Start, End) span.
type Range struct {
	Start, End Position
}

// Method is a single method declared directly inside an interface body.
// Embedded interfaces are not reported as methods.
type Method struct {
	Name      string
	NameRange Range
}

// Interface describes one interface type declaration found in a file.
type Interface struct {
	Name      string
	NameRange Range
	Methods   []Method
}

// File parses src as a Go source file (filename is used only for error
// messages) and returns every interface type declaration found, in source
// order.
func File(filename string, src []byte) ([]Interface, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, filename, src, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}

	var out []Interface
	for _, decl := range f.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.TYPE {
			continue
		}
		for _, spec := range gd.Specs {
			ts, ok := spec.(*ast.TypeSpec)
			if !ok {
				continue
			}
			it, ok := ts.Type.(*ast.InterfaceType)
			if !ok {
				continue
			}
			out = append(out, Interface{
				Name:      ts.Name.Name,
				NameRange: identRange(fset, ts.Name),
				Methods:   methods(fset, it),
			})
		}
	}
	return out, nil
}

func methods(fset *token.FileSet, it *ast.InterfaceType) []Method {
	if it.Methods == nil {
		return nil
	}
	var out []Method
	for _, field := range it.Methods.List {
		// Embedded interfaces have nil Names; method declarations always
		// carry a single name in field.Names.
		for _, n := range field.Names {
			out = append(out, Method{
				Name:      n.Name,
				NameRange: identRange(fset, n),
			})
		}
	}
	return out
}

func identRange(fset *token.FileSet, id *ast.Ident) Range {
	start := fset.Position(id.Pos())
	end := fset.Position(id.End())
	return Range{
		Start: Position{Line: start.Line - 1, Character: start.Column - 1},
		End:   Position{Line: end.Line - 1, Character: end.Column - 1},
	}
}
