package symlinks

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/opencontainers/runtime-spec/specs-go"
)

func TestCreateSymlinkInRoot(t *testing.T) {
	root := t.TempDir()
	link := "/usr/lib64/libcuda.so"

	if err := createSymlinkInRoot(root, "libcuda.so.1", link); err != nil {
		t.Fatal(err)
	}
	linkPath := filepath.Join(root, link)
	assertLinkTarget(t, linkPath, "libcuda.so.1")

	// Repeating the same operation is a no-op.
	if err := createSymlinkInRoot(root, "libcuda.so.1", link); err != nil {
		t.Fatal(err)
	}
	assertLinkTarget(t, linkPath, "libcuda.so.1")

	// An existing link or regular file is atomically replaced.
	if err := createSymlinkInRoot(root, "libcuda.so.2", link); err != nil {
		t.Fatal(err)
	}
	assertLinkTarget(t, linkPath, "libcuda.so.2")
	if err := os.Remove(linkPath); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(linkPath, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := createSymlinkInRoot(root, "libcuda.so.1", link); err != nil {
		t.Fatal(err)
	}
	assertLinkTarget(t, linkPath, "libcuda.so.1")
}

func TestCreateSymlinkInRootDoesNotEscape(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, "escape")); err != nil {
		t.Fatal(err)
	}

	err := createSymlinkInRoot(root, "target", "/escape/link")
	if err == nil {
		t.Fatal("expected an absolute parent symlink outside the root to be rejected")
	}
	if _, err := os.Lstat(filepath.Join(outside, "link")); !os.IsNotExist(err) {
		t.Fatalf("link escaped container root: %v", err)
	}
}

func TestRunCreatesLinksFromOCIState(t *testing.T) {
	root, stateFile := makeContainerState(t, "rootfs")
	cfg := &options{containerSpec: stateFile}
	if err := cfg.links.Set("libcuda.so.1::/usr/lib64/libcuda.so"); err != nil {
		t.Fatal(err)
	}
	if err := cfg.links.Set("libcuda.so.1::/usr/lib64/libcuda.so"); err != nil {
		t.Fatal(err)
	}

	if err := run(cfg); err != nil {
		t.Fatal(err)
	}
	assertLinkTarget(t, filepath.Join(root, "usr/lib64/libcuda.so"), "libcuda.so.1")
}

func TestRunRejectsInvalidInput(t *testing.T) {
	_, stateFile := makeContainerState(t, "rootfs")
	cfg := &options{containerSpec: stateFile}
	if err := cfg.links.Set("invalid"); err != nil {
		t.Fatal(err)
	}
	if err := run(cfg); err == nil {
		t.Fatal("expected invalid link specification to fail")
	}

	_, systemState := makeContainerState(t, "/")
	if err := run(&options{containerSpec: systemState}); err == nil {
		t.Fatal("expected system root to be rejected")
	}
}

func makeContainerState(t *testing.T, rootPath string) (string, string) {
	t.Helper()
	bundle := t.TempDir()
	root := rootPath
	if !filepath.IsAbs(rootPath) {
		root = filepath.Join(bundle, rootPath)
		if err := os.MkdirAll(root, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	writeJSON(t, filepath.Join(bundle, "config.json"), specs.Spec{
		Root: &specs.Root{Path: rootPath},
	})
	stateFile := filepath.Join(t.TempDir(), "state.json")
	writeJSON(t, stateFile, specs.State{Bundle: bundle})
	return root, stateFile
}

func writeJSON(t *testing.T, path string, value any) {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func assertLinkTarget(t *testing.T, link, target string) {
	t.Helper()
	got, err := os.Readlink(link)
	if err != nil {
		t.Fatal(err)
	}
	if got != target {
		t.Fatalf("link %s: got target %q, want %q", link, got, target)
	}
}
