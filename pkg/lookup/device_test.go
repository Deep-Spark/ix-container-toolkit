package lookup

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCharDeviceLocatorResolvesAbsPathUnderRoot(t *testing.T) {
	root := t.TempDir()
	devDir := filepath.Join(root, "dev")
	if err := os.MkdirAll(devDir, 0o755); err != nil {
		t.Fatal(err)
	}
	node := filepath.Join(devDir, "iluvatar0")
	if err := os.WriteFile(node, []byte("dev"), 0o644); err != nil {
		t.Fatal(err)
	}

	locator := NewCharDeviceLocator(WithRoot(root))
	got, err := locator.Locate("/dev/iluvatar0")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != node {
		t.Fatalf("got %v want [%q]", got, node)
	}
}

func TestCharDeviceLocatorResolvesRelativeName(t *testing.T) {
	root := t.TempDir()
	devDir := filepath.Join(root, "dev")
	if err := os.MkdirAll(devDir, 0o755); err != nil {
		t.Fatal(err)
	}
	node := filepath.Join(devDir, "itrctl")
	if err := os.WriteFile(node, []byte("ctl"), 0o644); err != nil {
		t.Fatal(err)
	}

	locator := NewCharDeviceLocator(WithRoot(root))
	got, err := locator.Locate("itrctl")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != node {
		t.Fatalf("got %v want [%q]", got, node)
	}
}
