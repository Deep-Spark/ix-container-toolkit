package cdi

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	ocispecs "github.com/opencontainers/runtime-spec/specs-go"
	"tags.cncf.io/container-device-interface/specs-go"

	"gitee.com/deep-spark/ix-container-runtime/internal/logger"
)

func TestInjectDevicesFromRegistry(t *testing.T) {
	dir := t.TempDir()
	hostLib := filepath.Join(dir, "libixml.so.1")
	if err := os.WriteFile(hostLib, []byte("lib"), 0o644); err != nil {
		t.Fatal(err)
	}

	yaml := `cdiVersion: "0.6.0"
kind: iluvatar.com/gpu
devices:
  - name: "0"
    containerEdits:
      deviceNodes:
        - path: /dev/iluvatar0
          type: c
          major: 237
          minor: 0
containerEdits:
  env:
    - IX_VISIBLE_DEVICES=void
  mounts:
    - hostPath: ` + hostLib + `
      containerPath: /lib64/libixml.so.1
      options:
        - ro
        - rbind
`
	if err := os.WriteFile(filepath.Join(dir, "ix.yaml"), []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}

	mod, err := New(
		WithLogger(&logger.NullLogger{}),
		WithSpecDirs(dir),
		WithDevices("iluvatar.com/gpu=0"),
	)
	if err != nil {
		t.Fatal(err)
	}
	if mod == nil {
		t.Fatal("expected modifier")
	}

	oci := &ocispecs.Spec{
		Process: &ocispecs.Process{},
	}
	if err := mod.Modify(oci); err != nil {
		t.Fatal(err)
	}

	foundEnv := false
	for _, e := range oci.Process.Env {
		if e == "IX_VISIBLE_DEVICES=void" {
			foundEnv = true
		}
	}
	if !foundEnv {
		t.Fatalf("expected IX_VISIBLE_DEVICES=void, got %v", oci.Process.Env)
	}

	foundMount := false
	for _, m := range oci.Mounts {
		if m.Source == hostLib && m.Destination == "/lib64/libixml.so.1" {
			foundMount = true
		}
	}
	if !foundMount {
		t.Fatalf("expected library mount, got %+v", oci.Mounts)
	}

	foundDev := false
	if oci.Linux != nil {
		for _, d := range oci.Linux.Devices {
			if d.Path == "/dev/iluvatar0" {
				foundDev = true
			}
		}
	}
	if !foundDev {
		t.Fatal("expected /dev/iluvatar0 in OCI linux.devices")
	}
}

func TestApplyEditsFromInMemorySpec(t *testing.T) {
	spec := &specs.Spec{
		Version: "0.6.0",
		Kind:    "runtime.iluvatar.com/gpu",
		Devices: []specs.Device{
			{
				Name: "0",
				ContainerEdits: specs.ContainerEdits{
					DeviceNodes: []*specs.DeviceNode{
						{Path: "/dev/iluvatar0", Type: "c", Major: 237, Minor: 0},
					},
				},
			},
		},
		ContainerEdits: specs.ContainerEdits{
			Env: []string{"IX_VISIBLE_DEVICES=void"},
		},
	}

	mod, err := New(
		WithLogger(&logger.NullLogger{}),
		WithSpec(spec),
	)
	if err != nil {
		t.Fatal(err)
	}

	oci := &ocispecs.Spec{Process: &ocispecs.Process{}}
	if err := mod.Modify(oci); err != nil {
		t.Fatal(err)
	}

	foundEnv := false
	for _, e := range oci.Process.Env {
		if strings.Contains(e, "IX_VISIBLE_DEVICES=void") {
			foundEnv = true
		}
	}
	if !foundEnv {
		t.Fatalf("expected void env, got %v", oci.Process.Env)
	}
	foundDev := false
	if oci.Linux != nil {
		for _, d := range oci.Linux.Devices {
			if d.Path == "/dev/iluvatar0" {
				foundDev = true
			}
		}
	}
	if !foundDev {
		t.Fatal("expected /dev/iluvatar0 from in-memory spec")
	}
}
