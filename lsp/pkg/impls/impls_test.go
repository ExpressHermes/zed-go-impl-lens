package impls

import (
	"context"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/ExpressHermes/zed-go-impl-lens/lsp/pkg/workspace"
)

func TestFind_BasicValueAndPointerReceivers(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", "..", "fixtures", "workspace", "basic"))
	if err != nil {
		t.Fatalf("abs: %v", err)
	}
	w := workspace.New(root)
	pkgs, err := w.Load(context.Background())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	res, err := Find(pkgs, "example.test/wsbasic", "Greeter")
	if err != nil {
		t.Fatalf("Find: %v", err)
	}

	var names []string
	for _, loc := range res.Locations {
		// Use the URI's basename + line for a stable comparison.
		base := filepath.Base(strings.TrimPrefix(loc.URI, "file://"))
		names = append(names, base)
	}
	sort.Strings(names)

	// Both implementers live in impl.go.
	wantCount := 2
	if len(res.Locations) != wantCount {
		t.Fatalf("got %d locations, want %d: %+v", len(res.Locations), wantCount, res.Locations)
	}
	for _, n := range names {
		if n != "impl.go" {
			t.Errorf("location in unexpected file: %s", n)
		}
	}
}

func TestFindMethod_ReturnsConcreteMethodLocations(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", "..", "fixtures", "workspace", "basic"))
	if err != nil {
		t.Fatalf("abs: %v", err)
	}
	w := workspace.New(root)
	pkgs, err := w.Load(context.Background())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	res, err := FindMethod(pkgs, "example.test/wsbasic", "Greeter", "Greet")
	if err != nil {
		t.Fatalf("FindMethod: %v", err)
	}
	if len(res.Locations) != 2 {
		t.Fatalf("got %d locations, want 2: %+v", len(res.Locations), res.Locations)
	}
	// Both concrete Greet methods live in impl.go.
	for _, loc := range res.Locations {
		base := filepath.Base(strings.TrimPrefix(loc.URI, "file://"))
		if base != "impl.go" {
			t.Errorf("location in unexpected file: %s", base)
		}
	}
	// Ranges must point at distinct lines (the two Greet funcs).
	if res.Locations[0].Range.Start.Line == res.Locations[1].Range.Start.Line {
		t.Errorf("both locations on same line — expected distinct method decls")
	}
}

func TestFindMethod_MissingMethodReturnsEmpty(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", "..", "fixtures", "workspace", "basic"))
	if err != nil {
		t.Fatalf("abs: %v", err)
	}
	w := workspace.New(root)
	pkgs, err := w.Load(context.Background())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	res, err := FindMethod(pkgs, "example.test/wsbasic", "Greeter", "NoSuchMethod")
	if err != nil {
		t.Fatalf("FindMethod: %v", err)
	}
	if len(res.Locations) != 0 {
		t.Errorf("got %d locations, want 0", len(res.Locations))
	}
}

func TestFind_InterfaceNotFound(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", "..", "fixtures", "workspace", "basic"))
	if err != nil {
		t.Fatalf("abs: %v", err)
	}
	w := workspace.New(root)
	pkgs, err := w.Load(context.Background())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	_, err = Find(pkgs, "example.test/wsbasic", "NoSuchInterface")
	if err == nil {
		t.Fatal("expected error for missing interface, got nil")
	}
}
