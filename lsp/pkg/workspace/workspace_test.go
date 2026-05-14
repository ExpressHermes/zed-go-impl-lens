package workspace

import (
	"context"
	"path/filepath"
	"testing"
)

func basicFixture(t *testing.T) string {
	t.Helper()
	abs, err := filepath.Abs(filepath.Join("..", "..", "..", "fixtures", "workspace", "basic"))
	if err != nil {
		t.Fatalf("abs: %v", err)
	}
	return abs
}

func TestLoad_FirstCallReturnsTypedPackages(t *testing.T) {
	w := New(basicFixture(t))
	pkgs, err := w.Load(context.Background())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(pkgs) == 0 {
		t.Fatal("expected at least one package, got 0")
	}
	var found bool
	for _, p := range pkgs {
		if p.Name != "wsbasic" {
			continue
		}
		if p.Types == nil {
			t.Fatalf("package %s has nil Types — load mode wrong?", p.PkgPath)
		}
		if p.TypesInfo == nil {
			t.Fatalf("package %s has nil TypesInfo", p.PkgPath)
		}
		obj := p.Types.Scope().Lookup("Greeter")
		if obj == nil {
			t.Fatalf("Greeter not found in package scope")
		}
		found = true
	}
	if !found {
		t.Fatalf("wsbasic package not in loaded set; got: %+v", pkgs)
	}
}

func TestLoad_SecondCallCached(t *testing.T) {
	w := New(basicFixture(t))
	first, err := w.Load(context.Background())
	if err != nil {
		t.Fatalf("Load 1: %v", err)
	}
	second, err := w.Load(context.Background())
	if err != nil {
		t.Fatalf("Load 2: %v", err)
	}
	if len(first) == 0 || len(second) == 0 {
		t.Fatal("empty package slice")
	}
	// Cached calls must return the exact same underlying package pointers.
	if first[0] != second[0] {
		t.Errorf("expected cached *packages.Package, got different instance")
	}
}

func TestInvalidate_BumpsVersionAndReloads(t *testing.T) {
	w := New(basicFixture(t))
	if v := w.Version(); v != 0 {
		t.Errorf("initial Version = %d, want 0", v)
	}
	first, err := w.Load(context.Background())
	if err != nil {
		t.Fatalf("Load 1: %v", err)
	}
	v1 := w.Version()
	if v1 == 0 {
		t.Errorf("Version after load = 0, expected non-zero")
	}

	w.Invalidate()
	if w.Version() == v1 {
		t.Errorf("Version did not change after Invalidate")
	}

	second, err := w.Load(context.Background())
	if err != nil {
		t.Fatalf("Load 2: %v", err)
	}
	if first[0] == second[0] {
		t.Errorf("expected fresh *packages.Package after Invalidate, got same instance")
	}
}
