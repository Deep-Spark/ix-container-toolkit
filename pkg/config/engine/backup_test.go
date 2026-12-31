package engine

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBackupExistingFiles(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	if err := os.WriteFile(path, []byte("before\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	backups, err := BackupExistingFiles(path, path, filepath.Join(dir, "missing.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if len(backups) != 1 {
		t.Fatalf("backups: got %d want 1", len(backups))
	}
	if !strings.HasPrefix(filepath.Base(backups[0]), "config.toml.iluvatar-backup-") {
		t.Fatalf("unexpected backup name %q", backups[0])
	}
	raw, err := os.ReadFile(backups[0])
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != "before\n" {
		t.Fatalf("backup contents: %q", raw)
	}
}
