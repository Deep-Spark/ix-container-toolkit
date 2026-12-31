package discover

import (
	"os"
	"path/filepath"
	"testing"

	"gitee.com/deep-spark/ix-container-runtime/internal/logger"
)

func TestCharDevicesRespectDevRoot(t *testing.T) {
	root := t.TempDir()
	devDir := filepath.Join(root, "dev")
	if err := os.MkdirAll(devDir, 0o755); err != nil {
		t.Fatal(err)
	}
	hostPath := filepath.Join(devDir, "iluvatar0")
	if err := os.WriteFile(hostPath, []byte("n"), 0o644); err != nil {
		t.Fatal(err)
	}

	d := NewCharDeviceDiscovererWithLogger(&logger.NullLogger{}, root, []string{"/dev/iluvatar0"})
	devices, err := d.Devices()
	if err != nil {
		t.Fatal(err)
	}
	if len(devices) != 1 {
		t.Fatalf("got %d devices, want 1: %+v", len(devices), devices)
	}
	if devices[0].HostPath != hostPath {
		t.Fatalf("HostPath: got %q want %q", devices[0].HostPath, hostPath)
	}
	if devices[0].Path != "/dev/iluvatar0" {
		t.Fatalf("Path: got %q want /dev/iluvatar0", devices[0].Path)
	}

	mounts, err := d.Mounts()
	if err != nil {
		t.Fatal(err)
	}
	if len(mounts) != 0 {
		t.Fatalf("char devices must not produce mounts, got %v", mounts)
	}
}

func TestCharDevicesMissingUnderDevRoot(t *testing.T) {
	root := t.TempDir()
	d := NewCharDeviceDiscovererWithLogger(&logger.NullLogger{}, root, []string{"/dev/iluvatar0"})
	devices, err := d.Devices()
	if err != nil {
		t.Fatal(err)
	}
	if len(devices) != 0 {
		t.Fatalf("expected no devices, got %+v", devices)
	}
}
