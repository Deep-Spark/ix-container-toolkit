package discover

import (
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
)

type countingDiscover struct {
	mountCalls atomic.Int32
}

func (c *countingDiscover) Devices() ([]Device, error) { return nil, nil }
func (c *countingDiscover) EnvVars() ([]EnvVar, error) { return nil, nil }
func (c *countingDiscover) Hooks() ([]Hook, error)     { return nil, nil }
func (c *countingDiscover) Mounts() ([]Mount, error) {
	c.mountCalls.Add(1)
	return []Mount{{HostPath: "/host/lib.so", Path: "/lib.so"}}, nil
}

func TestCacheMountsCalledOnce(t *testing.T) {
	inner := &countingDiscover{}
	cached := WithCache(inner)

	for i := 0; i < 3; i++ {
		mounts, err := cached.Mounts()
		if err != nil {
			t.Fatal(err)
		}
		if len(mounts) != 1 {
			t.Fatalf("expected one mount, got %d", len(mounts))
		}
	}
	if got := inner.mountCalls.Load(); got != 1 {
		t.Fatalf("expected one underlying Mounts call, got %d", got)
	}
}

func TestNewDriverFilesCachesLibraryDiscovery(t *testing.T) {
	root := t.TempDir()
	libDir := filepath.Join(root, "lib64")
	if err := os.MkdirAll(libDir, 0o755); err != nil {
		t.Fatal(err)
	}
	lib := filepath.Join(libDir, "libcuda.so.1")
	if err := os.WriteFile(lib, []byte("cuda"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("libcuda.so.1", filepath.Join(libDir, "libcuda.so")); err != nil {
		t.Fatal(err)
	}

	d, err := NewDriverFiles(DriverFiles{
		DriverRoot:      root,
		HookCreator:     NewHookCreator(WithIxCDIHookPath("/usr/local/bin/ix-cdi-hook")),
		Libraries:       []string{"libcuda.so*"},
		ContainerLibDir: "/usr/lib/x86_64-linux-gnu",
	})
	if err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 4; i++ {
		if _, err := d.Mounts(); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := d.Hooks(); err != nil {
		t.Fatal(err)
	}

	mounts, err := d.Mounts()
	if err != nil {
		t.Fatal(err)
	}
	got := mountPaths(mounts)
	if got[lib] != "/usr/lib/x86_64-linux-gnu/libcuda.so.1" {
		t.Fatalf("unexpected mounts: %v", got)
	}
}
