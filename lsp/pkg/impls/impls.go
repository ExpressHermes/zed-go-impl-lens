// Package impls finds all named types in a loaded workspace that implement a
// given interface. It uses types.Implements against both T and *T to catch
// pointer-receiver methods.
package impls

import (
	"fmt"
	"go/token"
	"go/types"
	"net/url"
	"path/filepath"

	"golang.org/x/tools/go/packages"

	"github.com/example/zed-go-impl-lens/lsp/pkg/scan"
)

type Location struct {
	URI   string
	Range scan.Range
}

type Result struct {
	Locations []Location
}

// Find looks up the interface named ifaceName in the package whose path is
// pkgPath, then returns the declaration locations of every named type across
// pkgs that implements it.
func Find(pkgs []*packages.Package, pkgPath, ifaceName string) (*Result, error) {
	iface, fset, err := findInterface(pkgs, pkgPath, ifaceName)
	if err != nil {
		return nil, err
	}

	res := &Result{}
	seen := map[*types.TypeName]bool{}

	for _, p := range pkgs {
		if p.Types == nil {
			continue
		}
		scope := p.Types.Scope()
		for _, name := range scope.Names() {
			obj, ok := scope.Lookup(name).(*types.TypeName)
			if !ok || seen[obj] {
				continue
			}
			named, ok := obj.Type().(*types.Named)
			if !ok {
				continue
			}
			// Skip the interface itself and any other interface types — an
			// interface "implementing" another is rarely what users want as a
			// jump target. v2 can expose this if needed.
			if _, isIface := named.Underlying().(*types.Interface); isIface {
				continue
			}
			if !types.Implements(named, iface) && !types.Implements(types.NewPointer(named), iface) {
				continue
			}
			seen[obj] = true
			res.Locations = append(res.Locations, locationFor(fset, obj))
		}
	}
	return res, nil
}

func findInterface(pkgs []*packages.Package, pkgPath, ifaceName string) (*types.Interface, *token.FileSet, error) {
	for _, p := range pkgs {
		if p.PkgPath != pkgPath || p.Types == nil {
			continue
		}
		obj := p.Types.Scope().Lookup(ifaceName)
		if obj == nil {
			continue
		}
		named, ok := obj.Type().(*types.Named)
		if !ok {
			return nil, nil, fmt.Errorf("%s.%s is not a named type", pkgPath, ifaceName)
		}
		iface, ok := named.Underlying().(*types.Interface)
		if !ok {
			return nil, nil, fmt.Errorf("%s.%s is not an interface", pkgPath, ifaceName)
		}
		return iface, p.Fset, nil
	}
	return nil, nil, fmt.Errorf("interface %s.%s not found in loaded packages", pkgPath, ifaceName)
}

func locationFor(fset *token.FileSet, obj *types.TypeName) Location {
	pos := fset.Position(obj.Pos())
	end := pos
	end.Column += len(obj.Name())
	return Location{
		URI: fileURI(pos.Filename),
		Range: scan.Range{
			Start: scan.Position{Line: pos.Line - 1, Character: pos.Column - 1},
			End:   scan.Position{Line: end.Line - 1, Character: end.Column - 1},
		},
	}
}

func fileURI(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}
	// On macOS/Linux paths start with "/" so we get file:///abs/path.
	u := &url.URL{Scheme: "file", Path: abs}
	return u.String()
}
