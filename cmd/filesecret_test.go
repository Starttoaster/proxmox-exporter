package cmd

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveFileValuePlain(t *testing.T) {
	got, err := resolveFileValue("my-secret-token")
	if err != nil {
		t.Fatalf("plain value must not error: %v", err)
	}
	if got != "my-secret-token" {
		t.Fatalf("plain value changed: %q", got)
	}
}

func TestResolveFileValueEmpty(t *testing.T) {
	got, err := resolveFileValue("")
	if err != nil {
		t.Fatalf("empty value must not error: %v", err)
	}
	if got != "" {
		t.Fatalf("empty value changed: %q", got)
	}
}

func TestResolveFileValueFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "token")
	// Docker secrets files typically end with a newline.
	if err := os.WriteFile(path, []byte("s3cret-token\n"), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := resolveFileValue("file://" + path)
	if err != nil {
		t.Fatalf("file value must not error: %v", err)
	}
	if got != "s3cret-token" {
		t.Fatalf("trailing newline not trimmed: %q", got)
	}
}

func TestResolveFileValueMissing(t *testing.T) {
	_, err := resolveFileValue("file://" + filepath.Join(t.TempDir(), "missing"))
	if err == nil {
		t.Fatal("missing file must error instead of starting with empty credentials")
	}
}

func TestResolveFileValueEmptyFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "token")
	if err := os.WriteFile(path, []byte("\n"), 0600); err != nil {
		t.Fatal(err)
	}
	_, err := resolveFileValue("file://" + path)
	if err == nil {
		t.Fatal("empty file must error instead of starting with empty credentials")
	}
}

func TestResolveFileValueTrimsEndsOnly(t *testing.T) {
	path := filepath.Join(t.TempDir(), "token")
	if err := os.WriteFile(path, []byte("  sec ret \r\n"), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := resolveFileValue("file://" + path)
	if err != nil {
		t.Fatalf("file value must not error: %v", err)
	}
	if got != "sec ret" {
		t.Fatalf("only surrounding whitespace may be trimmed: %q", got)
	}
}
