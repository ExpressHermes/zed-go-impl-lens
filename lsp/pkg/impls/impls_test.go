package impls

import (
	"context"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/example/zed-go-impl-lens/lsp/pkg/workspace"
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
