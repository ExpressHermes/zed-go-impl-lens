package scan

import (
	"os"
	"path/filepath"
	"testing"
)

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture %s: %v", path, err)
	}
	return b
}

func fixturePath(t *testing.T, rel string) string {
	t.Helper()
	// repo-root/fixtures/scan/... ; tests run from lsp/pkg/scan, so up 3.
	return filepath.Join("..", "..", "..", "fixtures", "scan", rel)
}

func TestFile_Basic(t *testing.T) {
	path := fixturePath(t, "basic/basic.go")
	src := mustRead(t, path)

	got, err := File(path, src)
	if err != nil {
		t.Fatalf("File: %v", err)
	}

	wantNames := []string{"Reader", "Writer", "Empty", "HasEmbed"}
	if len(got) != len(wantNames) {
		t.Fatalf("got %d interfaces, want %d: %+v", len(got), len(wantNames), got)
	}
	for i, w := range wantNames {
		if got[i].Name != w {
			t.Errorf("interface[%d]: name=%q want %q", i, got[i].Name, w)
		}
	}

	// Reader has one method, Read, at line 5 col 2 ("\tRead(...)" — tab is col 1).
	reader := got[0]
	if len(reader.Methods) != 1 {
		t.Fatalf("Reader: got %d methods, want 1: %+v", len(reader.Methods), reader.Methods)
	}
	if reader.Methods[0].Name != "Read" {
		t.Errorf("Reader.Methods[0].Name = %q, want Read", reader.Methods[0].Name)
	}
	if reader.Methods[0].NameRange.Start.Line != 4 {
		t.Errorf("Reader.Methods[0] line = %d, want 4", reader.Methods[0].NameRange.Start.Line)
	}

	// Writer has two methods, Write and Close.
	writer := got[1]
	wantMethods := []string{"Write", "Close"}
	if len(writer.Methods) != len(wantMethods) {
		t.Fatalf("Writer: got %d methods, want %d: %+v", len(writer.Methods), len(wantMethods), writer.Methods)
	}
	for i, w := range wantMethods {
		if writer.Methods[i].Name != w {
			t.Errorf("Writer.Methods[%d].Name = %q, want %q", i, writer.Methods[i].Name, w)
		}
	}

	// Empty has no methods.
	if len(got[2].Methods) != 0 {
		t.Errorf("Empty: got %d methods, want 0", len(got[2].Methods))
	}

	// HasEmbed: only Bar should be reported, not the embedded Reader.
	embed := got[3]
	if len(embed.Methods) != 1 || embed.Methods[0].Name != "Bar" {
		t.Errorf("HasEmbed methods = %+v, want exactly [Bar]", embed.Methods)
	}

	// Reader is declared on line 4 ("type Reader interface {"). LSP is 0-indexed,
	// so line 3, and "Reader" begins at column 5.
	r := got[0]
	if r.NameRange.Start.Line != 3 || r.NameRange.Start.Character != 5 {
		t.Errorf("Reader name start = %+v, want {3, 5}", r.NameRange.Start)
	}
	if r.NameRange.End.Line != 3 || r.NameRange.End.Character != 11 {
		t.Errorf("Reader name end = %+v, want {3, 11}", r.NameRange.End)
	}
}

func TestFile_Grouped(t *testing.T) {
	path := fixturePath(t, "grouped/grouped.go")
	src := mustRead(t, path)

	got, err := File(path, src)
	if err != nil {
		t.Fatalf("File: %v", err)
	}

	wantNames := []string{"A", "C"}
	if len(got) != len(wantNames) {
		t.Fatalf("got %d interfaces, want %d: %+v", len(got), len(wantNames), got)
	}
	for i, w := range wantNames {
		if got[i].Name != w {
			t.Errorf("interface[%d]: name=%q want %q", i, got[i].Name, w)
		}
	}
}

func TestFile_None(t *testing.T) {
	path := fixturePath(t, "none/none.go")
	src := mustRead(t, path)

	got, err := File(path, src)
	if err != nil {
		t.Fatalf("File: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("got %d interfaces, want 0: %+v", len(got), got)
	}
}

func TestFile_ParseError(t *testing.T) {
	_, err := File("broken.go", []byte("package x\nfunc ("))
	if err == nil {
		t.Fatal("expected parse error, got nil")
	}
}
