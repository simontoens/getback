package fileutils

import (
	"os"
	"testing"
)

func TestFileExists(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "fileutils-test-*")
	if err != nil {
		t.Fatal(err)
	}
	f.Close()

	if !FileExists(f.Name()) {
		t.Errorf("FileExists(%q) = false, want true", f.Name())
	}
	if FileExists(f.Name() + "-missing") {
		t.Errorf("FileExists(missing path) = true, want false")
	}
}

func TestIsDirectory(t *testing.T) {
	dir := t.TempDir()

	f, err := os.CreateTemp(dir, "fileutils-test-*")
	if err != nil {
		t.Fatal(err)
	}
	f.Close()

	if !IsDirectory(dir) {
		t.Errorf("IsDirectory(%q) = false, want true", dir)
	}
	if IsDirectory(f.Name()) {
		t.Errorf("IsDirectory(file) = true, want false")
	}
	if IsDirectory(dir + "/missing") {
		t.Errorf("IsDirectory(missing path) = true, want false")
	}
}
