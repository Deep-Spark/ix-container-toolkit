package ixcdi

import (
	"os"
	"path/filepath"
	"testing"

	"gitee.com/deep-spark/ix-container-runtime/internal/logger"
)

func TestManagementModeDiscoversDeviceNodesWithoutIXML(t *testing.T) {
	root := t.TempDir()
	devDir := filepath.Join(root, "dev")
	libDir := filepath.Join(root, "lib64")
	if err := os.MkdirAll(devDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(libDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(devDir, "iluvatar0"), []byte("gpu0"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(devDir, "iluvatar1"), []byte("gpu1"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(devDir, "itrctl"), []byte("ctl"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(libDir, "libixml.so.1"), []byte("lib"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(libDir, "libcuda.so.1"), []byte("cuda"), 0o644); err != nil {
		t.Fatal(err)
	}

	lib, err := New(
		WithLogger(&logger.NullLogger{}),
		WithMode(ModeManagement),
		WithDriverRoot(root),
		WithDevRoot(root),
		WithIxCDIHookPath("/usr/local/bin/ix-cdi-hook"),
	)
	if err != nil {
		t.Fatal(err)
	}

	specs, err := lib.GetDeviceSpecsByID("all")
	if err != nil {
		t.Fatal(err)
	}
	if len(specs) != 1 {
		t.Fatalf("got %d device specs, want 1 merged all device", len(specs))
	}
	if specs[0].Name != "all" {
		t.Fatalf("device name: got %q want all", specs[0].Name)
	}

	paths := make(map[string]bool)
	for _, d := range specs[0].ContainerEdits.DeviceNodes {
		paths[d.Path] = true
	}
	for _, want := range []string{"/dev/iluvatar0", "/dev/iluvatar1", "/dev/itrctl"} {
		if !paths[want] {
			t.Fatalf("missing device node %s in spec: %v", want, specs[0].ContainerEdits.DeviceNodes)
		}
	}

	edits, err := lib.GetCommonEdits()
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range edits.DeviceNodes {
		if d.Path == "/dev/itrctl" {
			t.Fatalf("itrctl should be on the all device in management mode, not common edits")
		}
	}
}
