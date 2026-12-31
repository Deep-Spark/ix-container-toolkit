package ldcache

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/opencontainers/runtime-spec/specs-go"
)

func TestRunRejectsSystemRoot(t *testing.T) {
	bundle := t.TempDir()
	spec := specs.Spec{Root: &specs.Root{Path: "/"}}
	specBytes, err := json.Marshal(spec)
	if err != nil {
		t.Fatal(err)
	}
	mustWrite(t, filepath.Join(bundle, "config.json"), string(specBytes))

	state := specs.State{Bundle: bundle}
	stateFile := filepath.Join(t.TempDir(), "state.json")
	stateBytes, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	mustWrite(t, stateFile, string(stateBytes))

	cfg := &options{
		ldconfigPath:  "/sbin/ldconfig",
		containerSpec: stateFile,
	}
	cfg.folders.Set("/usr/lib64")
	if err := run(cfg); err == nil {
		t.Fatal("expected system root to be rejected")
	}
}

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
