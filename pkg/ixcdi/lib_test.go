package ixcdi

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gitee.com/deep-spark/ix-container-runtime/internal/logger"
)

func TestGetCommonEditsIncludesDriverMountsAndHooks(t *testing.T) {
	root := t.TempDir()
	libDir := filepath.Join(root, "lib64")
	binDir := filepath.Join(root, "bin")
	devDir := filepath.Join(root, "dev")
	if err := os.MkdirAll(libDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(devDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(libDir, "libixml.so.1"), []byte("lib"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(libDir, "libcuda.so.1"), []byte("cuda"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(binDir, "ixsmi"), []byte("#!"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(devDir, "itrctl"), []byte("ctl"), 0o644); err != nil {
		t.Fatal(err)
	}

	lib, err := New(
		WithLogger(&logger.NullLogger{}),
		WithDriverRoot(root),
		WithDevRoot(root),
		WithIxCDIHookPath("/usr/local/bin/ix-cdi-hook"),
		WithLdconfigPath("/sbin/ldconfig"),
	)
	if err != nil {
		t.Fatal(err)
	}

	edits, err := lib.GetCommonEdits()
	if err != nil {
		t.Fatal(err)
	}
	if edits == nil || edits.ContainerEdits == nil {
		t.Fatal("expected container edits")
	}

	foundItrctl := false
	for _, d := range edits.DeviceNodes {
		if d.Path == "/dev/itrctl" {
			foundItrctl = true
			wantHost := filepath.Join(root, "dev", "itrctl")
			if d.HostPath != wantHost {
				t.Fatalf("itrctl HostPath: got %q want %q", d.HostPath, wantHost)
			}
		}
	}
	if !foundItrctl {
		t.Fatal("expected /dev/itrctl in common device nodes")
	}

	if len(edits.Mounts) == 0 {
		t.Fatal("expected driver mounts in common edits")
	}

	foundVoid := false
	for _, e := range edits.Env {
		if e == "IX_VISIBLE_DEVICES=void" {
			foundVoid = true
		}
	}
	if !foundVoid {
		t.Fatalf("expected IX_VISIBLE_DEVICES=void, got %v", edits.Env)
	}

	foundLdcache := false
	for _, h := range edits.Hooks {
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

func TestGetCommonEditsIncludesImexWhenSupported(t *testing.T) {
	root := t.TempDir()
	libDir := filepath.Join(root, "lib64")
	if err := os.MkdirAll(libDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{
		"libixml.so.1",
		"libcuda.so.1",
		"libimex_api.so.1.0.0",
		"libimex_client.so",
		"libbmemlink_driver.so.1.0.0",
		"libimexd_runtime.so.1.0.0",
	} {
		if err := os.WriteFile(filepath.Join(libDir, name), []byte(name), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	lib, err := New(
		WithLogger(&logger.NullLogger{}),
		WithDriverRoot(root),
		WithSupportedDriverCapabilities("utility,compute,imex"),
		WithIxCDIHookPath("/usr/local/bin/ix-cdi-hook"),
	)
	if err != nil {
		t.Fatal(err)
	}
	edits, err := lib.GetCommonEdits()
	if err != nil {
		t.Fatal(err)
	}

	found := map[string]bool{}
	for _, m := range edits.Mounts {
		base := filepath.Base(m.HostPath)
		found[base] = true
	}
	for _, want := range []string{
		"libimex_api.so.1.0.0",
		"libimex_client.so",
		"libbmemlink_driver.so.1.0.0",
		"libimexd_runtime.so.1.0.0",
	} {
		if !found[want] {
			t.Fatalf("expected imex mount %q, got mounts=%v", want, found)
		}
	}
}

func TestParseDeviceIndex(t *testing.T) {
	tests := []struct {
		id    string
		index int
		ok    bool
	}{
		{"0", 0, true},
		{"2", 2, true},
		{"gpu0", 0, true},
		{"gpu3", 3, true},
		{"GPU-abc", 0, false},
		{"none", 0, false},
		{"all", 0, false},
		{"-1", 0, false},
	}
	for _, tc := range tests {
		index, ok := parseDeviceIndex(tc.id)
		if ok != tc.ok || index != tc.index {
			t.Fatalf("%q: got (%d, %v) want (%d, %v)", tc.id, index, ok, tc.index, tc.ok)
		}
	}
}

func TestGetDeviceSpecsByIDNone(t *testing.T) {
	lib, err := New(WithLogger(&logger.NullLogger{}))
	if err != nil {
		t.Fatal(err)
	}

	specs, err := lib.GetDeviceSpecsByID("none")
	if err != nil {
		t.Fatal(err)
	}
	if len(specs) != 1 {
		t.Fatalf("got %d specs, want 1", len(specs))
	}
	if specs[0].Name != "none" {
		t.Fatalf("name: got %q want none", specs[0].Name)
	}
	if len(specs[0].ContainerEdits.Env) == 0 {
		t.Fatal("expected placeholder env on none device")
	}
}

func TestDisableAllHooks(t *testing.T) {
	root := t.TempDir()
	libDir := filepath.Join(root, "lib64")
	if err := os.MkdirAll(libDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(libDir, "libixml.so.1"), []byte("lib"), 0o644); err != nil {
		t.Fatal(err)
	}

	lib, err := New(
		WithLogger(&logger.NullLogger{}),
		WithDriverRoot(root),
		WithDisabledHooks("all"),
	)
	if err != nil {
		t.Fatal(err)
	}
	edits, err := lib.GetCommonEdits()
	if err != nil {
		t.Fatal(err)
	}
	if len(edits.Hooks) != 0 {
		t.Fatalf("expected no hooks, got %v", edits.Hooks)
	}
}

func TestEnableCudaCompatHook(t *testing.T) {
	root := t.TempDir()
	libDir := filepath.Join(root, "lib64")
	if err := os.MkdirAll(libDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(libDir, "libixml.so.1"), []byte("lib"), 0o644); err != nil {
		t.Fatal(err)
	}

	lib, err := New(
		WithLogger(&logger.NullLogger{}),
		WithDriverRoot(root),
		WithEnabledHooks("enable-cuda-compat"),
	)
	if err != nil {
		t.Fatal(err)
	}
	edits, err := lib.GetCommonEdits()
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, h := range edits.Hooks {
		if strings.Contains(strings.Join(h.Args, " "), "enable-cuda-compat") {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected enable-cuda-compat hook, got %v", edits.Hooks)
	}
}
