/**
# Copyright (c) 2026, Shanghai Iluvatar CoreX Semiconductor Co., Ltd.
# All Rights Reserved.
**/

package runtime

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gitee.com/deep-spark/ix-container-runtime/cmd/ix-ctk-installer/container"
	"github.com/urfave/cli/v2"
)

func TestContainerdSetupWritesDropIn(t *testing.T) {
	dir := t.TempDir()
	top := filepath.Join(dir, "config.toml")
	dropIn := filepath.Join(dir, "conf.d", "99-iluvatar.toml")
	toolkitRoot := filepath.Join(dir, "toolkit")
	if err := os.MkdirAll(toolkitRoot, 0755); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(toolkitRoot, "marker.bin")
	if err := os.WriteFile(marker, []byte("keep"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(top, []byte("version = 2\n"), 0644); err != nil {
		t.Fatal(err)
	}

	opts := &Options{
		Options: container.Options{
			TopLevelConfigPath: top,
			DropInConfig:       dropIn,
			RestartMode:        "none",
			RuntimeName:        "iluvatar",
			RuntimeDir:         toolkitRoot,
			SetAsDefault:       true,
		},
	}

	ctx := cli.NewContext(&cli.App{}, nil, nil)
	cfg := NewConfigurer("containerd", false)
	if err := cfg.Setup(ctx, opts); err != nil {
		t.Fatal(err)
	}

	mainRaw, err := os.ReadFile(top)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(mainRaw), "imports") {
		t.Fatalf("expected imports in top-level config:\n%s", mainRaw)
	}

	dropRaw, err := os.ReadFile(dropIn)
	if err != nil {
		t.Fatal(err)
	}
	out := string(dropRaw)
	if !strings.Contains(out, "iluvatar") {
		t.Fatalf("expected iluvatar in drop-in:\n%s", out)
	}
	if !strings.Contains(out, filepath.Join(toolkitRoot, "ix-container-runtime")) {
		t.Fatalf("expected toolkit runtime path in drop-in:\n%s", out)
	}
	if strings.Contains(out, "/usr/local/bin/ix-container-runtime") {
		t.Fatalf("drop-in still points at .run host path:\n%s", out)
	}

	if err := cfg.Cleanup(ctx, opts); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dropIn); !os.IsNotExist(err) {
		t.Fatalf("expected drop-in removed, err=%v", err)
	}
	// Cleanup must not remove $ROOT/toolkit .
	if _, err := os.Stat(marker); err != nil {
		t.Fatalf("expected toolkit marker to remain after Cleanup: %v", err)
	}
	if _, err := os.Stat(toolkitRoot); err != nil {
		t.Fatalf("expected toolkitRoot to remain after Cleanup: %v", err)
	}
}

func TestContainerdSetupRemapsDropInImportToHostPath(t *testing.T) {
	dir := t.TempDir()
	top := filepath.Join(dir, "config.toml")
	containerDropInDir := filepath.Join(dir, "runtime", "drop-in-config-dir")
	if err := os.MkdirAll(containerDropInDir, 0755); err != nil {
		t.Fatal(err)
	}
	dropIn := filepath.Join(containerDropInDir, "99-iluvatar.toml")
	hostDropIn := "/etc/containerd/conf.d/99-iluvatar.toml"
	toolkitRoot := filepath.Join(dir, "toolkit")
	if err := os.MkdirAll(toolkitRoot, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(top, []byte("version = 2\n"), 0644); err != nil {
		t.Fatal(err)
	}

	opts := &Options{
		Options: container.Options{
			TopLevelConfigPath:   top,
			DropInConfig:         dropIn,
			DropInConfigHostPath: hostDropIn,
			RestartMode:          "none",
			RuntimeName:          "iluvatar",
			RuntimeDir:           toolkitRoot,
			SetAsDefault:         true,
		},
	}

	ctx := cli.NewContext(&cli.App{}, nil, nil)
	cfg := NewConfigurer("containerd", false)
	if err := cfg.Setup(ctx, opts); err != nil {
		t.Fatal(err)
	}

	mainRaw, err := os.ReadFile(top)
	if err != nil {
		t.Fatal(err)
	}
	mainOut := string(mainRaw)
	if !strings.Contains(mainOut, `/etc/containerd/conf.d/*.toml`) {
		t.Fatalf("expected host-path import in top-level config:\n%s", mainOut)
	}
	if strings.Contains(mainOut, `/runtime/drop-in-config-dir`) {
		t.Fatalf("top-level config still references container mount path:\n%s", mainOut)
	}
	if _, err := os.Stat(dropIn); err != nil {
		t.Fatalf("expected drop-in written at container path: %v", err)
	}
}

func TestDockerSetupWritesDaemonJSON(t *testing.T) {
	dir := t.TempDir()
	daemon := filepath.Join(dir, "daemon.json")
	toolkitRoot := filepath.Join(dir, "toolkit")

	opts := &Options{
		Options: container.Options{
			TopLevelConfigPath: daemon,
			RestartMode:        "none",
			RuntimeName:        "iluvatar",
			RuntimeDir:         toolkitRoot,
			SetAsDefault:       true,
			EnableCDI:          true,
		},
	}
	ctx := cli.NewContext(&cli.App{}, nil, nil)
	cfg := NewConfigurer("docker", false)
	if err := cfg.Setup(ctx, opts); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(daemon)
	if err != nil {
		t.Fatal(err)
	}
	out := string(raw)
	if !strings.Contains(out, `"iluvatar"`) {
		t.Fatalf("missing iluvatar:\n%s", out)
	}
	if !strings.Contains(out, `"cdi": true`) && !strings.Contains(out, `"cdi":true`) {
		t.Fatalf("missing features.cdi:\n%s", out)
	}
}

func TestValidateRejectsUnknownRuntime(t *testing.T) {
	opts := &Options{}
	app := &cli.App{Flags: Flags(opts)}
	ctx := cli.NewContext(app, nil, nil)
	err := opts.Validate(nil, ctx, "podman", "/tmp/toolkit", false)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestCrioSetupOverridesRuntimeRootForAllIluvatarRuntimes(t *testing.T) {
	dir := t.TempDir()
	confDir := filepath.Join(dir, "crio.conf.d")
	if err := os.MkdirAll(confDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(confDir, "10-crio.conf"), []byte(`[crio.runtime]
default_runtime = "crun"

[crio.runtime.runtimes.crun]
runtime_path = "/usr/libexec/crio/crun"
runtime_root = "/run/crun"
monitor_path = "/usr/libexec/crio/conmon"
`), 0644); err != nil {
		t.Fatal(err)
	}

	dropIn := filepath.Join(confDir, "99-iluvatar.toml")
	toolkitRoot := filepath.Join(dir, "toolkit")
	if err := os.MkdirAll(toolkitRoot, 0755); err != nil {
		t.Fatal(err)
	}

	opts := &Options{
		Options: container.Options{
			TopLevelConfigPath: filepath.Join(dir, "crio.conf"),
			DropInConfig:       dropIn,
			RestartMode:        "none",
			RuntimeName:        "iluvatar",
			RuntimeDir:         toolkitRoot,
		},
	}
	ctx := cli.NewContext(&cli.App{}, nil, nil)
	cfg := NewConfigurer("crio", false)
	if err := cfg.Setup(ctx, opts); err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(dropIn)
	if err != nil {
		t.Fatal(err)
	}
	out := string(raw)
	if strings.Contains(out, `runtime_root = "/run/crun"`) {
		t.Fatalf("expected no inherited /run/crun:\n%s", out)
	}
	if strings.Count(out, `runtime_root = "/run/iluvatar"`) != 3 {
		t.Fatalf("expected /run/iluvatar for iluvatar, iluvatar-cdi, and iluvatar-legacy:\n%s", out)
	}
	for _, name := range []string{"iluvatar", "iluvatar-cdi", "iluvatar-legacy"} {
		if !strings.Contains(out, "[crio.runtime.runtimes."+name+"]") {
			t.Fatalf("missing runtime %s:\n%s", name, out)
		}
	}
}

func TestGetRuntimesPaths(t *testing.T) {
	runtimes := container.GetRuntimes(
		container.WithRoot("/usr/local/iluvatar/toolkit"),
		container.WithSetAsDefault(true),
	)
	def, ok := runtimes["iluvatar"]
	if !ok || !def.SetAsDefault {
		t.Fatalf("default runtime: %#v", def)
	}
	if def.Path != "/usr/local/iluvatar/toolkit/ix-container-runtime" {
		t.Fatalf("path: %s", def.Path)
	}
	if _, ok := runtimes["iluvatar-cdi"]; !ok {
		t.Fatal("missing iluvatar-cdi")
	}
	if _, ok := runtimes["iluvatar-legacy"]; !ok {
		t.Fatal("missing iluvatar-legacy")
	}
}
