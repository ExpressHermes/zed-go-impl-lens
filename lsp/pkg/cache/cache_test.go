package cache

import "testing"

type key struct{ pkg, name string }

func TestGet_EmptyReturnsFalse(t *testing.T) {
	c := New[key, string]()
	if _, ok := c.Get(key{"p", "I"}, 1); ok {
		t.Fatal("expected miss on empty cache")
	}
}

func TestPutThenGetAtSameVersionHits(t *testing.T) {
	c := New[key, string]()
	c.Put(key{"p", "I"}, 5, "hello")
	got, ok := c.Get(key{"p", "I"}, 5)
	if !ok {
		t.Fatal("expected hit")
	}
	if got != "hello" {
		t.Errorf("got %q want %q", got, "hello")
	}
}

func TestGetAtNewerVersionMisses(t *testing.T) {
	c := New[key, string]()
	c.Put(key{"p", "I"}, 5, "hello")
	if _, ok := c.Get(key{"p", "I"}, 6); ok {
		t.Fatal("expected miss when current version > stored version")
	}
}

func TestPutOverwrites(t *testing.T) {
	c := New[key, string]()
	c.Put(key{"p", "I"}, 5, "old")
	c.Put(key{"p", "I"}, 6, "new")
	got, ok := c.Get(key{"p", "I"}, 6)
	if !ok || got != "new" {
		t.Errorf("got %q ok=%v, want \"new\" ok=true", got, ok)
	}
}
