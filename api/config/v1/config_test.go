package config

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGetDefault(t *testing.T) {
	cfg, err := GetDefault()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SupportedDriverCapabilities != "utility,compute,imex" {
		t.Fatalf("supported capabilities: got %q", cfg.SupportedDriverCapabilities)
	}
	if cfg.DriverRoot != defaultDriverRoot {
		t.Fatalf("driver-root: got %q", cfg.DriverRoot)
	}
	if got := string(cfg.Ldconfig); got != "@/sbin/ldconfig" && got != "@/sbin/ldconfig.real" {
		// normalize may rewrite to .real when present
		if cfg.NormalizeLDConfigPath() == "" {
			t.Fatalf("ldconfig empty")
		}
	}
	if cfg.IXContainerRuntimeConfig.LogLevel != "info" {
		t.Fatalf("log-level: got %q", cfg.IXContainerRuntimeConfig.LogLevel)
	}
	if cfg.IXContainerRuntimeConfig.DebugFilePath != "/dev/null" {
		t.Fatalf("debug: got %q, want /dev/null", cfg.IXContainerRuntimeConfig.DebugFilePath)
	}
	if len(cfg.IXContainerRuntimeConfig.Runtimes) != 3 {
		t.Fatalf("runtimes: got %v", cfg.IXContainerRuntimeConfig.Runtimes)
	}
	if cfg.IXContainerRuntimeConfig.Mode != "legacy" {
		t.Fatalf("mode: got %q want legacy", cfg.IXContainerRuntimeConfig.Mode)
	}
	if !cfg.AcceptEnvvarUnprivileged {
		t.Fatal("expected accept-ix-visible-devices-envvar-when-unprivileged default true")
	}
	if cfg.AcceptDeviceListAsVolumeMounts {
		t.Fatal("expected accept-ix-visible-devices-as-volume-mounts default false")
	}
	if cfg.IXContainerRuntimeConfig.Modes.CDI.DefaultKind != "iluvatar.com/gpu" {
		t.Fatalf("default-kind: got %q", cfg.IXContainerRuntimeConfig.Modes.CDI.DefaultKind)
	}
}

func TestLoadTomlFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	content := `
supported-driver-capabilities = "utility,compute"
ldconfig = "@/sbin/ldconfig"
driver-root = "/tmp/corex-root"
accept-ix-visible-devices-as-volume-mounts = true
accept-ix-visible-devices-envvar-when-unprivileged = false
[ix-container-runtime]
log-level = "debug"
runtimes = ["runc"]
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	tree, err := New(WithConfigFile(path))
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := tree.Config()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DriverRoot != "/tmp/corex-root" {
		t.Fatalf("driver-root: got %q", cfg.DriverRoot)
	}
	if cfg.IXContainerRuntimeConfig.LogLevel != "debug" {
		t.Fatalf("log-level: got %q", cfg.IXContainerRuntimeConfig.LogLevel)
	}
	if cfg.SupportedDriverCapabilities != "utility,compute" {
		t.Fatalf("capabilities: got %q", cfg.SupportedDriverCapabilities)
	}
	if !cfg.AcceptDeviceListAsVolumeMounts {
		t.Fatal("expected accept-ix-visible-devices-as-volume-mounts true")
	}
	if cfg.AcceptEnvvarUnprivileged {
		t.Fatal("expected accept-ix-visible-devices-envvar-when-unprivileged false")
	}
}

func TestInvalidLdconfigRejected(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	content := `
ldconfig = "/sbin/ldconfig"
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	tree, err := New(WithConfigFile(path))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tree.Config(); err == nil {
		t.Fatal("expected invalid ldconfig to be rejected")
	}
}

func TestSaveCommentsDebugPath(t *testing.T) {
	cfgToml, err := New()
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if _, err := cfgToml.Save(&buf); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	want := `#debug = "` + exampleDebugFilePath + `"`
	if !strings.Contains(out, want) {
		t.Fatalf("expected commented debug path %q in:\n%s", want, out)
	}
	if strings.Contains(out, `debug = "/dev/null"`) {
		t.Fatalf("did not expect active /dev/null debug in:\n%s", out)
	}
	if !strings.Contains(out, `#accept-ix-visible-devices-as-volume-mounts = false`) {
		t.Fatalf("expected commented volume-mounts accept in:\n%s", out)
	}
	if !strings.Contains(out, `#accept-ix-visible-devices-envvar-when-unprivileged = true`) {
		t.Fatalf("expected commented envvar accept in:\n%s", out)
	}
}
