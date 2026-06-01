package media

import (
	"bytes"
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

func TestSanitizeOriginalFilename(t *testing.T) {
	if SanitizeOriginalFilename("../../etc/passwd") != "passwd" {
		t.Fatalf("basename should be passwd, got %q", SanitizeOriginalFilename("../../etc/passwd"))
	}
	if SanitizeOriginalFilename("") != "file" {
		t.Fatal("empty")
	}
	if SanitizeOriginalFilename("..") != "file" {
		t.Fatal("dotdot")
	}
	if !strings.Contains(SanitizeOriginalFilename("weird name!.txt"), "weird") {
		t.Fatal(SanitizeOriginalFilename("weird name!.txt"))
	}
}

func TestAllowedMime_and_GuessExt_and_IsImageMime(t *testing.T) {
	if !AllowedMime("image/jpeg") || !AllowedMime("IMAGE/PNG ") {
		t.Fatal("image")
	}
	if AllowedMime("image/svg+xml") {
		t.Fatal("svg disallowed")
	}
	if !AllowedMime("application/pdf") || !AllowedMime("text/plain") {
		t.Fatal("doc types")
	}
	if GuessExtFromMime("image/jpeg") != ".jpg" || GuessExtFromMime("unknown") != "" {
		t.Fatal("ext")
	}
	if !IsImageMime("image/webp") || IsImageMime("application/pdf") {
		t.Fatal("IsImageMime")
	}
}

func TestStore_FilePath_and_Save_Remove(t *testing.T) {
	root := t.TempDir()
	s := &Store{Root: root}
	if _, err := s.FilePath(".."); err == nil {
		t.Fatal("expected error for ..")
	}
	absInput := filepath.Join(root, "abs")
	if _, err := s.FilePath(absInput); err == nil {
		t.Fatal("expected error for absolute")
	}
	rel := filepath.Join("person1", "f.txt")
	abs, err := s.FilePath(rel)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(abs, root) {
		t.Fatalf("%s not under %s", abs, root)
	}
	r, n, err := s.Save("person1", "hello.txt", bytes.NewReader([]byte("abc")))
	if err != nil || n != 3 || r == "" {
		t.Fatalf("Save: rel=%q n=%d err=%v", r, n, err)
	}
	if err := s.Remove(r); err != nil {
		t.Fatal(err)
	}
}

type errReader struct{}

func (errReader) Read(p []byte) (int, error) {
	return 0, errors.New("read failed")
}

func TestStore_Save_propagatesCopyError(t *testing.T) {
	s := &Store{Root: t.TempDir()}
	_, _, err := s.Save("p1", "x.txt", errReader{})
	if err == nil || !strings.Contains(err.Error(), "read failed") {
		t.Fatalf("got %v", err)
	}
}

func TestStore_Remove_invalidPath(t *testing.T) {
	s := &Store{Root: t.TempDir()}
	if err := s.Remove("../escape"); err == nil {
		t.Fatal("expected error")
	}
}

func TestFilePath_exactlyRoot(t *testing.T) {
	root := t.TempDir()
	s := &Store{Root: root}
	// filepath.Clean(".") under root is still under root; join with empty relative handled - use single segment.
	rel := "."
	abs, err := s.FilePath(rel)
	if err != nil {
		t.Fatal(err)
	}
	if abs != root && !strings.HasPrefix(abs, root+string(filepath.Separator)) {
		t.Fatalf("got %q want under %q", abs, root)
	}
}
