package dns

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestManagerAddListDelete(t *testing.T) {
	path := filepath.Join(t.TempDir(), "resolv.conf")
	manager := NewManager(path)

	if err := manager.Add("8.8.8.8"); err != nil {
		t.Fatalf("add first dns: %v", err)
	}
	if err := manager.Add("1.1.1.1"); err != nil {
		t.Fatalf("add second dns: %v", err)
	}

	got, err := manager.List()
	if err != nil {
		t.Fatalf("list dns: %v", err)
	}
	want := []string{"8.8.8.8", "1.1.1.1"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("servers mismatch: got %v, want %v", got, want)
	}

	if err := manager.Delete("8.8.8.8"); err != nil {
		t.Fatalf("delete dns: %v", err)
	}

	got, err = manager.List()
	if err != nil {
		t.Fatalf("list after delete: %v", err)
	}
	want = []string{"1.1.1.1"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("servers mismatch after delete: got %v, want %v", got, want)
	}
}

func TestManagerPreservesNonNameserverLines(t *testing.T) {
	path := filepath.Join(t.TempDir(), "resolv.conf")
	initial := "search example.local\noptions edns0\nnameserver 8.8.8.8\n"
	if err := os.WriteFile(path, []byte(initial), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	manager := NewManager(path)
	if err := manager.Delete("8.8.8.8"); err != nil {
		t.Fatalf("delete dns: %v", err)
	}

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	want := "search example.local\noptions edns0\n"
	if string(content) != want {
		t.Fatalf("file content mismatch: got %q, want %q", string(content), want)
	}
}

func TestManagerAddAppendsAfterFileWithoutTrailingNewline(t *testing.T) {
	path := filepath.Join(t.TempDir(), "resolv.conf")
	initial := "search example.local"
	if err := os.WriteFile(path, []byte(initial), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	manager := NewManager(path)
	if err := manager.Add("8.8.8.8"); err != nil {
		t.Fatalf("add dns: %v", err)
	}

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	want := "search example.local\nnameserver 8.8.8.8\n"
	if string(content) != want {
		t.Fatalf("file content mismatch: got %q, want %q", string(content), want)
	}
}

func TestManagerRejectsInvalidAddress(t *testing.T) {
	manager := NewManager(filepath.Join(t.TempDir(), "resolv.conf"))

	if err := manager.Add("not-an-ip"); !errors.Is(err, ErrInvalidAddress) {
		t.Fatalf("expected invalid address error on add, got %v", err)
	}
	if err := manager.Delete("999.999.999.999"); !errors.Is(err, ErrInvalidAddress) {
		t.Fatalf("expected invalid address error on delete, got %v", err)
	}
}

func TestManagerDetectsDuplicateAndMissingServer(t *testing.T) {
	manager := NewManager(filepath.Join(t.TempDir(), "resolv.conf"))

	if err := manager.Add("8.8.8.8"); err != nil {
		t.Fatalf("add dns: %v", err)
	}
	if err := manager.Add("8.8.8.8"); !errors.Is(err, ErrAlreadyExists) {
		t.Fatalf("expected already exists error, got %v", err)
	}
	if err := manager.Delete("1.1.1.1"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected not found error, got %v", err)
	}
}
