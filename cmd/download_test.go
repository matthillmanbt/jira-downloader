package cmd

import (
	"os"
	"path/filepath"
	"testing"
)

func TestUniquePath(t *testing.T) {
	dir := t.TempDir()

	// No collision — returns original path
	p := uniquePath(filepath.Join(dir, "file.png"))
	if filepath.Base(p) != "file.png" {
		t.Errorf("expected file.png, got %s", filepath.Base(p))
	}

	// Create file.png so next call collides
	os.WriteFile(filepath.Join(dir, "file.png"), []byte("x"), 0644)
	p = uniquePath(filepath.Join(dir, "file.png"))
	if filepath.Base(p) != "file_1.png" {
		t.Errorf("expected file_1.png, got %s", filepath.Base(p))
	}

	// Create file_1.png so next call collides again
	os.WriteFile(filepath.Join(dir, "file_1.png"), []byte("x"), 0644)
	p = uniquePath(filepath.Join(dir, "file.png"))
	if filepath.Base(p) != "file_2.png" {
		t.Errorf("expected file_2.png, got %s", filepath.Base(p))
	}
}

func TestUniquePath_NoExtension(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "Makefile"), []byte("x"), 0644)

	p := uniquePath(filepath.Join(dir, "Makefile"))
	if filepath.Base(p) != "Makefile_1" {
		t.Errorf("expected Makefile_1, got %s", filepath.Base(p))
	}
}
