// Package workspace owns the loaded view of the user's Go modules. It calls
// golang.org/x/tools/go/packages.Load lazily on first need and re-runs it on
// Invalidate. Each successful load bumps a monotonically increasing Version
// stamp that downstream caches use to detect staleness.
package workspace

import (
	"context"
	"fmt"
	"sync"

	"golang.org/x/tools/go/packages"
)

const loadMode = packages.NeedName |
	packages.NeedFiles |
	packages.NeedImports |
	packages.NeedTypes |
	packages.NeedTypesInfo |
	packages.NeedSyntax |
	packages.NeedDeps

type Workspace struct {
	root string

	mu      sync.Mutex
	pkgs    []*packages.Package
	loaded  bool
	dirty   bool
	version int64
}

func New(root string) *Workspace {
	return &Workspace{root: root}
}

// Load returns the workspace's packages, running packages.Load on first call
// or after Invalidate, otherwise returning the cached slice.
func (w *Workspace) Load(ctx context.Context) ([]*packages.Package, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.loaded && !w.dirty {
		return w.pkgs, nil
	}
	cfg := &packages.Config{
		Mode:    loadMode,
		Context: ctx,
		Dir:     w.root,
	}
	pkgs, err := packages.Load(cfg, "./...")
	if err != nil {
		return nil, fmt.Errorf("packages.Load: %w", err)
	}
	w.pkgs = pkgs
	w.loaded = true
	w.dirty = false
	w.version++
	return w.pkgs, nil
}

// Invalidate marks the cached package set as stale; the next Load will
// re-run packages.Load and bump Version.
func (w *Workspace) Invalidate() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.dirty = true
	w.version++
}

// Version returns the current workspace version stamp. It changes on every
// successful Load and on every Invalidate.
func (w *Workspace) Version() int64 {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.version
}
