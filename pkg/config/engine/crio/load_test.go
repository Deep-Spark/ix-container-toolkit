/**
# Copyright (c) 2026, Shanghai Iluvatar CoreX Semiconductor Co., Ltd.
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.
**/

package crio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gitee.com/deep-spark/ix-container-runtime/internal/logger"
)

func TestLoadMergedConfigFromDropInDirOnly(t *testing.T) {
	dir := t.TempDir()
	confDir := filepath.Join(dir, "crio.conf.d")
	if err := os.MkdirAll(confDir, 0o755); err != nil {
		t.Fatal(err)
	}

	baseConfig := `[crio.runtime]
default_runtime = "crun"

[crio.runtime.runtimes.crun]
runtime_path = "/usr/libexec/crio/crun"
runtime_root = "/run/crun"
monitor_path = "/usr/libexec/crio/conmon"

[crio.runtime.runtimes.runc]
runtime_path = "/usr/libexec/crio/runc"
runtime_root = "/run/runc"
monitor_path = "/usr/libexec/crio/conmon"
`
	if err := os.WriteFile(filepath.Join(confDir, "10-crio.conf"), []byte(baseConfig), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := New(
		WithLogger(logger.New()),
		WithPath(filepath.Join(dir, "crio.conf")),
	)
	if err != nil {
		t.Fatal(err)
	}

	if got := cfg.DefaultRuntime(); got != "crun" {
		t.Fatalf("DefaultRuntime() = %q, want crun", got)
	}
}

func TestLoadMergedConfigMergesMainAndDropIns(t *testing.T) {
	dir := t.TempDir()
	mainPath := filepath.Join(dir, "crio.conf")
	confDir := filepath.Join(dir, "crio.conf.d")
	if err := os.MkdirAll(confDir, 0o755); err != nil {
		t.Fatal(err)
	}

	mainConfig := `[crio.runtime]
default_runtime = "runc"

[crio.runtime.runtimes.runc]
runtime_path = "/usr/bin/runc"
runtime_type = "oci"
`
	dropInConfig := `[crio.runtime.runtimes.crun]
runtime_path = "/usr/libexec/crio/crun"
monitor_path = "/usr/libexec/crio/conmon"
`
	if err := os.WriteFile(mainPath, []byte(mainConfig), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(confDir, "10-crio.conf"), []byte(dropInConfig), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := New(
		WithLogger(logger.New()),
		WithPath(mainPath),
	)
	if err != nil {
		t.Fatal(err)
	}

	c := cfg.(*Config)
	if got := c.GetPath([]string{"crio", "runtime", "runtimes", "crun", "monitor_path"}); got != "/usr/libexec/crio/conmon" {
		t.Fatalf("crun monitor_path = %v", got)
	}
}

func TestDropInUsesDefaultRuntimeOptions(t *testing.T) {
	dir := t.TempDir()
	confDir := filepath.Join(dir, "crio.conf.d")
	if err := os.MkdirAll(confDir, 0o755); err != nil {
		t.Fatal(err)
	}

	baseConfig := `[crio.runtime]
default_runtime = "crun"

[crio.runtime.runtimes.crun]
runtime_path = "/usr/libexec/crio/crun"
runtime_root = "/run/crun"
monitor_path = "/usr/libexec/crio/conmon"
`
	if err := os.WriteFile(filepath.Join(confDir, "10-crio.conf"), []byte(baseConfig), 0o644); err != nil {
		t.Fatal(err)
	}

	dropInPath := filepath.Join(confDir, "99-iluvatar.toml")
	cfg, err := New(
		WithLogger(logger.New()),
		WithPath(filepath.Join(dir, "crio.conf")),
		WithDropIn(true),
	)
	if err != nil {
		t.Fatal(err)
	}

	for _, rt := range []struct {
		name string
		path string
	}{
		{"iluvatar", "/usr/local/iluvatar/toolkit/ix-container-runtime"},
		{"iluvatar-cdi", "/usr/local/iluvatar/toolkit/ix-container-runtime.cdi"},
		{"iluvatar-legacy", "/usr/local/iluvatar/toolkit/ix-container-runtime.legacy"},
	} {
		if err := cfg.AddRuntime(rt.name, rt.path, false); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := cfg.Save(dropInPath); err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(dropInPath)
	if err != nil {
		t.Fatal(err)
	}
	out := string(raw)
	if !strings.Contains(out, `monitor_path = "/usr/libexec/crio/conmon"`) {
		t.Fatalf("expected monitor_path copied from crun runtime:\n%s", out)
	}
	if strings.Contains(out, `runtime_root = "/run/crun"`) {
		t.Fatalf("iluvatar runtimes must not inherit crun runtime_root:\n%s", out)
	}
	if strings.Count(out, `runtime_root = "/run/iluvatar"`) != 3 {
		t.Fatalf("expected runtime_root=/run/iluvatar for all three iluvatar runtimes:\n%s", out)
	}
}
