/**
# Copyright (c) 2026, Shanghai Iluvatar CoreX Semiconductor Co., Ltd.
# All Rights Reserved.
**/

package toolkit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gitee.com/deep-spark/ix-container-runtime/internal/logger"
	"github.com/urfave/cli/v2"
)

func TestInstallCopiesBinariesAndWrappers(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()
	artifacts := []string{
		runtimeBinary,
		runtimeBinary + ".cdi",
		runtimeBinary + ".legacy",
		ctkBinary,
		cdiHookBinary,
	}
	for _, name := range artifacts {
		if err := os.WriteFile(filepath.Join(src, name), []byte("#!/bin/sh\nexit 0\n"), 0755); err != nil {
			t.Fatal(err)
		}
	}

	installer := NewInstaller(
		WithLogger(&logger.NullLogger{}),
		WithSourceRoot(src),
		WithToolkitRoot(dst),
	)
	app := &cli.App{Flags: Flags(&Options{})}
	ctx := cli.NewContext(app, nil, nil)
	opts := &Options{DriverRoot: "/usr/local/corex", ContainerRuntimeRuntimes: []string{"runc"}}
	if err := installer.Install(ctx, opts); err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{
		runtimeBinary,
		runtimeBinary + ".real",
		runtimeBinary + ".cdi",
		runtimeBinary + ".cdi.real",
		runtimeBinary + ".legacy",
		runtimeBinary + ".legacy.real",
		ctkBinary,
		cdiHookBinary,
	} {
		path := filepath.Join(dst, name)
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("missing %s: %v", name, err)
		}
	}

	sharedConfig := filepath.Join(dst, ".config", "ix-container-runtime", "config.toml")
	for _, name := range []string{runtimeBinary, runtimeBinary + ".cdi", runtimeBinary + ".legacy"} {
		wrapper, err := os.ReadFile(filepath.Join(dst, name))
		if err != nil {
			t.Fatal(err)
		}
		text := string(wrapper)
		if !strings.Contains(text, configFileOverrideEnv) {
			t.Fatalf("%s wrapper missing config override:\n%s", name, text)
		}
		if !strings.Contains(text, `grep -e "^iluvatar "`) {
			t.Fatalf("%s wrapper missing iluvatar module check:\n%s", name, text)
		}
		if !strings.Contains(text, filepath.Join(dst, name+".real")) {
			t.Fatalf("%s wrapper missing real binary:\n%s", name, text)
		}
		if !strings.Contains(text, sharedConfig) {
			t.Fatalf("%s wrapper does not point at shared config.toml:\n%s", name, text)
		}
		if strings.Contains(text, "config.cdi.toml") || strings.Contains(text, "config.legacy.toml") {
			t.Fatalf("%s wrapper still uses a split config file:\n%s", name, text)
		}
	}

	cfg, err := os.ReadFile(sharedConfig)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(cfg), `driver-root = "/usr/local/corex"`) {
		t.Fatalf("config missing driver-root:\n%s", cfg)
	}
	if !strings.Contains(string(cfg), `mode = "legacy"`) {
		t.Fatalf("default config missing legacy mode:\n%s", cfg)
	}

	if _, err := os.Stat(filepath.Join(dst, ".config", "ix-container-runtime", "config.cdi.toml")); !os.IsNotExist(err) {
		t.Fatalf("expected no config.cdi.toml, err=%v", err)
	}
	if _, err := os.Stat(filepath.Join(dst, ".config", "ix-container-runtime", "config.legacy.toml")); !os.IsNotExist(err) {
		t.Fatalf("expected no config.legacy.toml, err=%v", err)
	}
}

func TestValidateOptionsCreateDeviceNodes(t *testing.T) {
	installer := NewInstaller(
		WithLogger(&logger.NullLogger{}),
		WithToolkitRoot(t.TempDir()),
	)

	opts := &Options{CDIEnabled: false}
	opts.SetCreateDeviceNodes([]string{"control"})
	if err := installer.ValidateOptions(opts); err != nil {
		t.Fatal(err)
	}
	if len(opts.createDeviceNodes) != 0 {
		t.Fatalf("expected device node creation disabled without CDI, got %v", opts.createDeviceNodes)
	}

	opts = &Options{CDIEnabled: true, CDIOutputDir: "/var/run/cdi", CDIKind: "iluvatar.com/gpu"}
	opts.SetCreateDeviceNodes([]string{"control"})
	if err := installer.ValidateOptions(opts); err != nil {
		t.Fatal(err)
	}
	if len(opts.createDeviceNodes) != 1 || opts.createDeviceNodes[0] != "control" {
		t.Fatalf("expected control mode, got %v", opts.createDeviceNodes)
	}

	opts = &Options{CDIEnabled: true, CDIOutputDir: "/var/run/cdi", CDIKind: "iluvatar.com/gpu"}
	opts.SetCreateDeviceNodes([]string{"none"})
	if err := installer.ValidateOptions(opts); err != nil {
		t.Fatal(err)
	}
	if len(opts.createDeviceNodes) != 0 {
		t.Fatalf("expected none to disable creation, got %v", opts.createDeviceNodes)
	}

	opts = &Options{CDIEnabled: true, CDIOutputDir: "/var/run/cdi", CDIKind: "iluvatar.com/gpu"}
	opts.SetCreateDeviceNodes([]string{"gpu"})
	if err := installer.ValidateOptions(opts); err == nil {
		t.Fatal("expected invalid create-device-nodes value")
	}
}

func TestResolvedDevRoot(t *testing.T) {
	opts := &Options{}
	if got := opts.resolvedDevRoot(); got != "/" {
		t.Fatalf("default: got %q want /", got)
	}
	opts.DevRoot = "/host"
	if got := opts.resolvedDevRoot(); got != "/host" {
		t.Fatalf("dev-root: got %q want /host", got)
	}
	opts.DevRootCtrPath = "/ctr"
	if got := opts.resolvedDevRoot(); got != "/ctr" {
		t.Fatalf("ctr-path: got %q want /ctr", got)
	}
}

func TestFindExecutableLooksInUsrBin(t *testing.T) {
	src := t.TempDir()
	if err := os.MkdirAll(filepath.Join(src, "usr", "bin"), 0755); err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(src, "usr", "bin", "ix-ctk")
	if err := os.WriteFile(want, []byte("x"), 0755); err != nil {
		t.Fatal(err)
	}
	got, err := findExecutable(src, "ix-ctk")
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("got %s want %s", got, want)
	}
}
