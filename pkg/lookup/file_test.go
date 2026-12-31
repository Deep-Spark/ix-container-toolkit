package lookup

import (
	"os"
	"path/filepath"
	"testing"

	"gitee.com/deep-spark/ix-container-runtime/internal/logger"
)

func TestAssertRegularFileRejectsSymlink(t *testing.T) {
	dir := t.TempDir()
	lib := filepath.Join(dir, "libcuda.so.1")
	if err := os.WriteFile(lib, []byte("cuda"), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "libcuda.so")
	if err := os.Symlink("libcuda.so.1", link); err != nil {
		t.Fatal(err)
	}

	if err := AssertRegularFile(link); err == nil {
		t.Fatal("expected symlink to be rejected")
	}
	if err := AssertRegularFile(lib); err != nil {
		t.Fatalf("expected regular file to pass: %v", err)
	}
}

func TestFileLocatorSkipsSymlinks(t *testing.T) {
	dir := t.TempDir()
	lib := filepath.Join(dir, "libcuda.so.1")
	if err := os.WriteFile(lib, []byte("cuda"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("libcuda.so.1", filepath.Join(dir, "libcuda.so")); err != nil {
		t.Fatal(err)
	}

	locator := NewFileLocator(
		WithLogger(&logger.NullLogger{}),
		WithRoot(dir),
		WithFilter(AssertRegularFile),
	)
	located, err := locator.Locate("libcuda.so*")
	if err != nil {
		t.Fatal(err)
	}
	if len(located) != 1 || located[0] != lib {
		t.Fatalf("got %v, want only %q", located, lib)
	}
}

func TestResolveUnderRootAbsoluteSymlink(t *testing.T) {
	root := t.TempDir()
	realLibDir := filepath.Join(root, "usr/local/corex-5.0.0/lib64")
	if err := os.MkdirAll(realLibDir, 0o755); err != nil {
		t.Fatal(err)
	}
	lib := filepath.Join(realLibDir, "libixml.so.1")
	if err := os.WriteFile(lib, []byte("lib"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "usr/local"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/usr/local/corex-5.0.0", filepath.Join(root, "usr/local/corex")); err != nil {
		t.Fatal(err)
	}

	got := resolveUnderRoot(root, filepath.Join(root, "usr/local/corex/lib64"))
	want := filepath.Join(root, "usr/local/corex-5.0.0/lib64")
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}

	locator := NewFileLocator(
		WithLogger(&logger.NullLogger{}),
		WithRoot(root),
		WithSearchPaths("usr/local/corex/lib64"),
		WithFilter(AssertRegularFile),
	)
	located, err := locator.Locate("libixml.so*")
	if err != nil {
		t.Fatal(err)
	}
	if len(located) != 1 || located[0] != lib {
		t.Fatalf("got %v want %q", located, lib)
	}
}
