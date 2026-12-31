package discover

import (
	"os"
	"path/filepath"
	"testing"

	"gitee.com/deep-spark/ix-container-runtime/pkg/lookup"
)

func TestMountsDiscoversFiles(t *testing.T) {
	dir := t.TempDir()
	lib := filepath.Join(dir, "libixml.so.1")
	if err := os.WriteFile(lib, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	locator := lookup.NewFileLocator(lookup.WithRoot(dir))
	d := NewMounts(nil, locator, dir, []string{"libixml.so*"})
	mounts, err := d.Mounts()
	if err != nil {
		t.Fatal(err)
	}
	if len(mounts) == 0 {
		t.Fatal("expected at least one mount")
	}
	if mounts[0].HostPath != lib {
		t.Fatalf("host path: got %q want %q", mounts[0].HostPath, lib)
	}
	if mounts[0].Path != "/libixml.so.1" && mounts[0].Path != lib {
		t.Fatalf("container path: got %q", mounts[0].Path)
	}
}

func TestMountsEmptyWhenMissing(t *testing.T) {
	dir := t.TempDir()
	locator := lookup.NewFileLocator(lookup.WithRoot(dir))
	d := NewMounts(nil, locator, dir, []string{"missing.so*"})
	mounts, err := d.Mounts()
	if err != nil {
		t.Fatal(err)
	}
	if len(mounts) != 0 {
		t.Fatalf("expected no mounts, got %v", mounts)
	}
}
