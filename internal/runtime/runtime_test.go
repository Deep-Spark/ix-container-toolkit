/**
# Copyright (c) 2026, Shanghai Iluvatar CoreX Semiconductor Co., Ltd.
# All Rights Reserved.
**/

package runtime

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	apiconfig "gitee.com/deep-spark/ix-container-runtime/api/config/v1"
	"gitee.com/deep-spark/ix-container-runtime/internal/config/image"
	"gitee.com/deep-spark/ix-container-runtime/internal/logger"
	"gitee.com/deep-spark/ix-container-runtime/internal/modifier"
)

func TestApplyModeOverride(t *testing.T) {
	r := New(WithModeOverride("cdi")).(*rt)
	cfg, err := apiconfig.GetDefault()
	if err != nil {
		t.Fatal(err)
	}
	cfg.IXContainerRuntimeConfig.Mode = "legacy"
	r.applyModeOverride(cfg)
	if cfg.IXContainerRuntimeConfig.Mode != "cdi" {
		t.Fatalf("mode=%q, want cdi", cfg.IXContainerRuntimeConfig.Mode)
	}

	unchanged := New().(*rt)
	cfg.IXContainerRuntimeConfig.Mode = "legacy"
	unchanged.applyModeOverride(cfg)
	if cfg.IXContainerRuntimeConfig.Mode != "legacy" {
		t.Fatalf("empty override changed mode to %q", cfg.IXContainerRuntimeConfig.Mode)
	}
}

func TestWithModeOverrideSelectsModifiersIgnoringConfig(t *testing.T) {
	dir := t.TempDir()
	spec := `cdiVersion: "0.6.0"
kind: iluvatar.com/gpu
devices:
  - name: "0"
    containerEdits:
      env:
        - IX_VISIBLE_DEVICES=void
`
	if err := os.WriteFile(filepath.Join(dir, "ix.yaml"), []byte(spec), 0o644); err != nil {
		t.Fatal(err)
	}

	img, err := image.New(image.WithEnv([]string{image.EnvVarIXVisibleDevices + "=0"}))
	if err != nil {
		t.Fatal(err)
	}

	newCfg := func(mode string) *apiconfig.Config {
		cfg, err := apiconfig.GetDefault()
		if err != nil {
			t.Fatal(err)
		}
		cfg.IXContainerRuntimeConfig.Mode = mode
		cfg.IXContainerRuntimeConfig.Modes.CDI.SpecDirs = []string{dir}
		return cfg
	}

	cdiCfg := newCfg("legacy")
	New(WithModeOverride("cdi")).(*rt).applyModeOverride(cdiCfg)
	cdiMod, err := modifier.NewModifiers(&logger.NullLogger{}, img, cdiCfg, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if cdiMod == nil {
		t.Fatal("expected CDI modifier")
	}
	if got := fmt.Sprintf("%T", cdiMod); !strings.Contains(got, "fromRegistry") {
		t.Fatalf("override cdi: got %s, want CDI fromRegistry", got)
	}

	legacyCfg := newCfg("cdi")
	New(WithModeOverride("legacy")).(*rt).applyModeOverride(legacyCfg)
	legacyMod, err := modifier.NewModifiers(&logger.NullLogger{}, img, legacyCfg, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if legacyMod == nil {
		t.Fatal("expected legacy modifier")
	}
	if got := fmt.Sprintf("%T", legacyMod); !strings.Contains(got, "list") {
		t.Fatalf("override legacy: got %s, want modifier list", got)
	}
}
