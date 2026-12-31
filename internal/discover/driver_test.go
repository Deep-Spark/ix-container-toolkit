package discover

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gitee.com/deep-spark/ix-container-runtime/internal/logger"
)

func TestNewDriverFilesRelativeToDriverRoot(t *testing.T) {
	root := t.TempDir()
	libDir := filepath.Join(root, "lib64")
	binDir := filepath.Join(root, "bin")
	if err := os.MkdirAll(libDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	lib := filepath.Join(libDir, "libixml.so.1")
	if err := os.WriteFile(lib, []byte("lib"), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(binDir, "ixsmi")
	if err := os.WriteFile(bin, []byte("#!"), 0o755); err != nil {
		t.Fatal(err)
	}

	d, err := NewDriverFiles(DriverFiles{
		Logger:      &logger.NullLogger{},
		DriverRoot:  root,
		HookCreator: NewHookCreator(WithIxCDIHookPath("/usr/local/bin/ix-cdi-hook")),
		Libraries:   []string{"libixml.so*"},
		Binaries:    []string{"ixsmi"},
	})
	if err != nil {
		t.Fatal(err)
	}

	mounts, err := d.Mounts()
	if err != nil {
		t.Fatal(err)
	}
	got := mountPaths(mounts)
	if got[lib] != "/lib64/libixml.so.1" && got[lib] != lib {
		t.Fatalf("lib container path: %q (mounts=%v)", got[lib], mounts)
	}
	if got[bin] != "/bin/ixsmi" && got[bin] != bin {
		t.Fatalf("bin container path: %q (mounts=%v)", got[bin], mounts)
	}
}

func TestNewDriverFilesContainerDirs(t *testing.T) {
	root := t.TempDir()
	libDir := filepath.Join(root, "lib64")
	binDir := filepath.Join(root, "bin")
	if err := os.MkdirAll(libDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	lib := filepath.Join(libDir, "libcuda.so.1")
	if err := os.WriteFile(lib, []byte("cuda"), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(binDir, "ixsmi")
	if err := os.WriteFile(bin, []byte("#!"), 0o755); err != nil {
		t.Fatal(err)
	}

	d, err := NewDriverFiles(DriverFiles{
		Logger:          &logger.NullLogger{},
		DriverRoot:      root,
		HookCreator:     NewHookCreator(WithLdconfigPath("/sbin/ldconfig")),
		Libraries:       []string{"libcuda.so*"},
		Binaries:        []string{"ixsmi"},
		ContainerLibDir: "/usr/lib/x86_64-linux-gnu",
		ContainerBinDir: "/usr/bin",
	})
	if err != nil {
		t.Fatal(err)
	}

	mounts, err := d.Mounts()
	if err != nil {
		t.Fatal(err)
	}
	got := mountPaths(mounts)
	if got[lib] != "/usr/lib/x86_64-linux-gnu/libcuda.so.1" {
		t.Fatalf("lib container path: got %q", got[lib])
	}
	if got[bin] != "/usr/bin/ixsmi" {
		t.Fatalf("bin container path: got %q", got[bin])
	}

	hooks, err := d.Hooks()
	if err != nil {
		t.Fatal(err)
	}
	foundLdcache := false
	for _, h := range hooks {
		joined := strings.Join(h.Args, " ")
		if strings.Contains(joined, "update-ldcache") {
			foundLdcache = true
		}
		if strings.Contains(joined, "enable-cuda-compat") {
			t.Fatalf("enable-cuda-compat should be disabled by default, args=%v", h.Args)
		}
	}
	if !foundLdcache {
		t.Fatal("expected update-ldcache hook")
	}
}

func TestNewDriverFilesSkipsLibrarySymlinks(t *testing.T) {
	root := t.TempDir()
	libDir := filepath.Join(root, "lib64")
	if err := os.MkdirAll(libDir, 0o755); err != nil {
		t.Fatal(err)
	}
	lib := filepath.Join(libDir, "libcuda.so.1")
	if err := os.WriteFile(lib, []byte("cuda"), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(libDir, "libcuda.so")
	if err := os.Symlink("libcuda.so.1", link); err != nil {
		t.Fatal(err)
	}

	d, err := NewDriverFiles(DriverFiles{
		Logger:          &logger.NullLogger{},
		DriverRoot:      root,
		HookCreator:     NewHookCreator(WithIxCDIHookPath("/usr/local/bin/ix-cdi-hook")),
		Libraries:       []string{"libcuda.so*"},
		ContainerLibDir: "/usr/lib/x86_64-linux-gnu",
	})
	if err != nil {
		t.Fatal(err)
	}

	mounts, err := d.Mounts()
	if err != nil {
		t.Fatal(err)
	}
	got := mountPaths(mounts)
	if len(got) != 1 {
		t.Fatalf("expected one library mount, got %v", got)
	}
	if got[lib] != "/usr/lib/x86_64-linux-gnu/libcuda.so.1" {
		t.Fatalf("lib container path: got %q", got[lib])
	}
	if _, mounted := got[link]; mounted {
		t.Fatalf("symlink should not be mounted: %q", link)
	}

	hooks, err := d.Hooks()
	if err != nil {
		t.Fatal(err)
	}
	foundSymlinkHook := false
	for _, h := range hooks {
		joined := strings.Join(h.Args, " ")
		if strings.Contains(joined, "create-symlinks") && strings.Contains(joined, "libcuda.so.1::/usr/lib/x86_64-linux-gnu/libcuda.so") {
			foundSymlinkHook = true
		}
	}
	if !foundSymlinkHook {
		t.Fatal("expected create-symlinks hook for libcuda.so")
	}
}

func TestNewDriverFilesImexLibrariesAndSymlinks(t *testing.T) {
	root := t.TempDir()
	libDir := filepath.Join(root, "lib64")
	if err := os.MkdirAll(libDir, 0o755); err != nil {
		t.Fatal(err)
	}

	writeLibChain := func(base string) string {
		real := filepath.Join(libDir, base+".1.0.0")
		if err := os.WriteFile(real, []byte(base), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(base+".1.0.0", filepath.Join(libDir, base+".1")); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(base+".1", filepath.Join(libDir, base)); err != nil {
			t.Fatal(err)
		}
		return real
	}

	api := writeLibChain("libimex_api.so")
	bmem := writeLibChain("libbmemlink_driver.so")
	runtime := writeLibChain("libimexd_runtime.so")
	client := filepath.Join(libDir, "libimex_client.so")
	if err := os.WriteFile(client, []byte("client"), 0o644); err != nil {
		t.Fatal(err)
	}

	d, err := NewDriverFiles(DriverFiles{
		Logger:          &logger.NullLogger{},
		DriverRoot:      root,
		HookCreator:     NewHookCreator(WithIxCDIHookPath("/usr/local/bin/ix-cdi-hook")),
		Libraries: []string{
			"libbmemlink_driver.so*",
			"libimex_api.so*",
			"libimex_client.so*",
			"libimexd_runtime.so*",
		},
		ContainerLibDir: "/usr/lib/x86_64-linux-gnu",
	})
	if err != nil {
		t.Fatal(err)
	}

	mounts, err := d.Mounts()
	if err != nil {
		t.Fatal(err)
	}
	got := mountPaths(mounts)
	for _, lib := range []string{api, bmem, runtime, client} {
		if got[lib] == "" {
			t.Fatalf("expected mount for %s, got %v", lib, got)
		}
	}
	if len(got) != 4 {
		t.Fatalf("expected 4 regular-file mounts, got %v", got)
	}

	hooks, err := d.Hooks()
	if err != nil {
		t.Fatal(err)
	}
	joinedHooks := ""
	for _, h := range hooks {
		joinedHooks += strings.Join(h.Args, " ") + "\n"
	}
	for _, want := range []string{
		"libimex_api.so.1::/usr/lib/x86_64-linux-gnu/libimex_api.so",
		"libimex_api.so.1.0.0::/usr/lib/x86_64-linux-gnu/libimex_api.so.1",
		"libbmemlink_driver.so.1::/usr/lib/x86_64-linux-gnu/libbmemlink_driver.so",
		"libimexd_runtime.so.1::/usr/lib/x86_64-linux-gnu/libimexd_runtime.so",
	} {
		if !strings.Contains(joinedHooks, want) {
			t.Fatalf("expected create-symlinks spec %q in hooks:\n%s", want, joinedHooks)
		}
	}
}

func TestResolveLibDirPrefersLib64(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "lib64"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := ResolveLibDir(root); got != filepath.Join(root, "lib64") {
		t.Fatalf("got %q", got)
	}
}

func TestNewDriverFilesCorexLayout(t *testing.T) {
	root := t.TempDir()
	// Empty top-level lib64 mimics Ubuntu host /host/lib64 without Iluvatar libs.
	if err := os.MkdirAll(filepath.Join(root, "lib64"), 0o755); err != nil {
		t.Fatal(err)
	}
	corexLibDir := filepath.Join(root, "usr/local/corex/lib64")
	corexBinDir := filepath.Join(root, "usr/local/corex/bin")
	if err := os.MkdirAll(corexLibDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(corexBinDir, 0o755); err != nil {
		t.Fatal(err)
	}
	lib := filepath.Join(corexLibDir, "libixml.so.1")
	if err := os.WriteFile(lib, []byte("lib"), 0o644); err != nil {
		t.Fatal(err)
	}
	cuda := filepath.Join(corexLibDir, "libcuda.so.1")
	if err := os.WriteFile(cuda, []byte("cuda"), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(corexBinDir, "ixsmi")
	if err := os.WriteFile(bin, []byte("#!"), 0o755); err != nil {
		t.Fatal(err)
	}

	d, err := NewDriverFiles(DriverFiles{
		Logger:      &logger.NullLogger{},
		DriverRoot:  root,
		HookCreator: NewHookCreator(WithIxCDIHookPath("/usr/local/bin/ix-cdi-hook")),
		Libraries:   []string{"libixml.so*", "libcuda.so*"},
		Binaries:    []string{"ixsmi"},
	})
	if err != nil {
		t.Fatal(err)
	}

	mounts, err := d.Mounts()
	if err != nil {
		t.Fatal(err)
	}
	got := mountPaths(mounts)
	if got[lib] == "" {
		t.Fatalf("libixml not found under corex layout, mounts=%v", mounts)
	}
	if got[cuda] == "" {
		t.Fatalf("libcuda not found under corex layout, mounts=%v", mounts)
	}
	if got[bin] == "" {
		t.Fatalf("ixsmi not found under corex layout, mounts=%v", mounts)
	}
}

func TestNewDriverFilesOperatorDriverLayout(t *testing.T) {
	root := t.TempDir()
	corexLibDir := filepath.Join(root, "corex/lib64")
	corexBinDir := filepath.Join(root, "corex/bin")
	if err := os.MkdirAll(corexLibDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(corexBinDir, 0o755); err != nil {
		t.Fatal(err)
	}
	cuda := filepath.Join(corexLibDir, "libcuda.so.1")
	if err := os.WriteFile(cuda, []byte("cuda"), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(corexBinDir, "ixsmi")
	if err := os.WriteFile(bin, []byte("#!"), 0o755); err != nil {
		t.Fatal(err)
	}

	d, err := NewDriverFiles(DriverFiles{
		Logger:      &logger.NullLogger{},
		DriverRoot:  root,
		HookCreator: NewHookCreator(WithIxCDIHookPath("/usr/local/bin/ix-cdi-hook")),
		Libraries:   []string{"libcuda.so*"},
		Binaries:    []string{"ixsmi"},
	})
	if err != nil {
		t.Fatal(err)
	}

	mounts, err := d.Mounts()
	if err != nil {
		t.Fatal(err)
	}
	got := mountPaths(mounts)
	if got[cuda] == "" {
		t.Fatalf("libcuda not found under operator driver layout, mounts=%v", mounts)
	}
	if got[bin] == "" {
		t.Fatalf("ixsmi not found under operator driver layout, mounts=%v", mounts)
	}
}

func TestNewDriverFilesCorexAbsoluteSymlink(t *testing.T) {
	root := t.TempDir()
	realLibDir := filepath.Join(root, "usr/local/corex-5.0.0/lib64")
	realBinDir := filepath.Join(root, "usr/local/corex-5.0.0/bin")
	if err := os.MkdirAll(realLibDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(realBinDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "usr/local"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/usr/local/corex-5.0.0", filepath.Join(root, "usr/local/corex")); err != nil {
		t.Fatal(err)
	}
	lib := filepath.Join(realLibDir, "libixml.so.1")
	if err := os.WriteFile(lib, []byte("lib"), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(realBinDir, "ixsmi")
	if err := os.WriteFile(bin, []byte("#!"), 0o755); err != nil {
		t.Fatal(err)
	}

	d, err := NewDriverFiles(DriverFiles{
		Logger:      &logger.NullLogger{},
		DriverRoot:  root,
		HookCreator: NewHookCreator(WithIxCDIHookPath("/usr/local/bin/ix-cdi-hook")),
		Libraries:   []string{"libixml.so*"},
		Binaries:    []string{"ixsmi"},
	})
	if err != nil {
		t.Fatal(err)
	}

	mounts, err := d.Mounts()
	if err != nil {
		t.Fatal(err)
	}
	got := mountPaths(mounts)
	if got[lib] == "" {
		t.Fatalf("libixml not found through absolute corex symlink, mounts=%v", mounts)
	}
	if got[bin] == "" {
		t.Fatalf("ixsmi not found through absolute corex symlink, mounts=%v", mounts)
	}
}

func mountPaths(mounts []Mount) map[string]string {
	out := make(map[string]string)
	for _, m := range mounts {
		out[m.HostPath] = m.Path
	}
	return out
}
