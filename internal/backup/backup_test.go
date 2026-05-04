package backup

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestFileOnlyInSource(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	files := map[string]string{
		"subdir/file.txt":        "hello backup",
		"subdir/nested/data.txt": "nested content",
		"other/notes.txt":        "some notes",
	}
	for rel, content := range files {
		writeFile(src, rel, content)
	}

	if err := RunBackup(src, dst, false, io.Discard); err != nil {
		t.Fatalf("RunBackup failed: %v", err)
	}

	for rel, want := range files {
		got := readFile(dst, rel)
		if got != want {
			t.Errorf("%s: got %q want %q", rel, got, want)
		}
	}
}

func TestFilesSameBytesDestOlderMtime(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	writeFile(src, "file.txt", "same content")
	writeFile(dst, "file.txt", "same content")

	dstPath := filepath.Join(dst, "file.txt")
	srcPath := filepath.Join(src, "file.txt")

	older := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	if err := os.Chtimes(dstPath, older, older); err != nil {
		panic(err)
	}
	newer := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	if err := os.Chtimes(srcPath, newer, newer); err != nil {
		panic(err)
	}

	if err := RunBackup(src, dst, false, io.Discard); err != nil {
		t.Fatalf("RunBackup failed: %v", err)
	}

	info, err := os.Stat(dstPath)
	if err != nil {
		panic(err)
	}
	if !info.ModTime().Equal(older) {
		t.Errorf("expected dst file to be untouched but mtime changed")
	}
}

func TestFilesSameBytesDestNewerMtime(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	writeFile(src, "file.txt", "same content")
	writeFile(dst, "file.txt", "same content")

	dstPath := filepath.Join(dst, "file.txt")
	srcPath := filepath.Join(src, "file.txt")

	older := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	if err := os.Chtimes(srcPath, older, older); err != nil {
		panic(err)
	}
	newer := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	if err := os.Chtimes(dstPath, newer, newer); err != nil {
		panic(err)
	}

	if err := RunBackup(src, dst, false, io.Discard); err != nil {
		t.Fatalf("RunBackup failed: %v", err)
	}

	info, err := os.Stat(dstPath)
	if err != nil {
		panic(err)
	}
	if !info.ModTime().Equal(newer) {
		t.Errorf("expected dst file to be untouched but mtime changed")
	}
}

func TestFileContentSame(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	writeFile(src, "subdir/file.txt", "same content")
	writeFile(dst, "subdir/file.txt", "same content")

	dstPath := filepath.Join(dst, "subdir/file.txt")
	info, err := os.Stat(dstPath)
	if err != nil {
		panic(err)
	}
	mtimeBefore := info.ModTime()

	if err := RunBackup(src, dst, false, io.Discard); err != nil {
		t.Fatalf("RunBackup failed: %v", err)
	}

	info, err = os.Stat(dstPath)
	if err != nil {
		panic(err)
	}
	if !info.ModTime().Equal(mtimeBefore) {
		t.Errorf("expected dst file to be untouched but mtime changed")
	}
}

func TestFileContentDiffers(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	writeFile(src, "subdir/file.txt", "source content")
	writeFile(dst, "subdir/file.txt", "old dest content")

	if err := RunBackup(src, dst, false, io.Discard); err != nil {
		t.Fatalf("RunBackup failed: %v", err)
	}

	got := readFile(dst, "subdir/file.txt")
	if got != "source content" {
		t.Errorf("content mismatch: got %q want %q", got, "source content")
	}
}

func TestFileOnlyInDest(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	writeFile(dst, "subdir/orphan.txt", "i should be deleted")

	if err := RunBackup(src, dst, false, io.Discard); err != nil {
		t.Fatalf("RunBackup failed: %v", err)
	}

	_, err := os.Stat(filepath.Join(dst, "subdir/orphan.txt"))
	if !os.IsNotExist(err) {
		t.Errorf("expected subdir/orphan.txt to be deleted from dst")
	}
}

func TestDryRunFileOnlyInSource(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	writeFile(src, "subdir/file.txt", "hello backup")

	var out bytes.Buffer
	if err := RunBackup(src, dst, true, &out); err != nil {
		t.Fatalf("RunBackup failed: %v", err)
	}

	_, err := os.Stat(filepath.Join(dst, "subdir/file.txt"))
	if !os.IsNotExist(err) {
		t.Errorf("dry-run should not have copied file to dst")
	}

	if !strings.Contains(out.String(), "subdir/file.txt") {
		t.Errorf("expected output to mention subdir/file.txt, got: %s", out.String())
	}
}

func TestDryRunFileOnlyInDest(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	writeFile(dst, "subdir/orphan.txt", "i should not be deleted")

	var out bytes.Buffer
	if err := RunBackup(src, dst, true, &out); err != nil {
		t.Fatalf("RunBackup failed: %v", err)
	}

	_, err := os.Stat(filepath.Join(dst, "subdir/orphan.txt"))
	if os.IsNotExist(err) {
		t.Errorf("dry-run should not have deleted file from dst")
	}

	if !strings.Contains(out.String(), "subdir/orphan.txt") {
		t.Errorf("expected output to mention subdir/orphan.txt, got: %s", out.String())
	}
}

func TestDryRunFileContentDiffers(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	writeFile(src, "subdir/file.txt", "source content")
	writeFile(dst, "subdir/file.txt", "old dest content")

	var out bytes.Buffer
	if err := RunBackup(src, dst, true, &out); err != nil {
		t.Fatalf("RunBackup failed: %v", err)
	}

	got := readFile(dst, "subdir/file.txt")
	if got != "old dest content" {
		t.Errorf("dry-run should not have overwritten dst file, got: %q", got)
	}

	if !strings.Contains(out.String(), "subdir/file.txt") {
		t.Errorf("expected output to mention subdir/file.txt, got: %s", out.String())
	}
}

func writeFile(root, rel, content string) {
	path := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		panic(err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		panic(err)
	}
}

func readFile(root, rel string) string {
	b, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		panic(err)
	}
	return string(b)
}
