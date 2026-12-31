package ldconfig

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestNormalizeHostLdconfigPath(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "ldconfig")
	if err := os.WriteFile(path, nil, 0755); err != nil {
		t.Fatal(err)
	}
	if got := normalizeHostLdconfigPath(path); got != path {
		t.Fatalf("got %q, want %q", got, path)
	}
	if err := os.WriteFile(path+".real", nil, 0755); err != nil {
		t.Fatal(err)
	}
	if got := normalizeHostLdconfigPath(path); got != path+".real" {
		t.Fatalf("got %q, want %q", got, path+".real")
	}
}

func TestFilterDirectories(t *testing.T) {
	dir := t.TempDir()
	included := filepath.Join(dir, "included.conf")
	if err := os.WriteFile(included, []byte("/opt/lib\n"), 0600); err != nil {
		t.Fatal(err)
	}
	top := filepath.Join(dir, "ld.so.conf")
	content := "include " + included + "\n/usr/local/lib\n"
	if err := os.WriteFile(top, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	l := &Ldconfig{isDebianLikeContainer: true}
	got, err := l.filterDirectories(top, "/opt/lib", "/usr/local/lib", "/extra/lib")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"/extra/lib"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestCreateLdsoconfdFile(t *testing.T) {
	dir := t.TempDir()
	if err := createLdsoconfdFile(dir, "00-ixcr-*.conf", "/a", "/b", "/a"); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("got %d files, want 1", len(entries))
	}
	content, err := os.ReadFile(filepath.Join(dir, entries[0].Name()))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(content), "/a\n/b\n"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestNewFromArgs(t *testing.T) {
	l, err := NewFromArgs(
		"reexec-update-ldcache",
		"--ldconfig-path", "/sbin/ldconfig",
		"--container-root", "/container",
		"--is-debian-like-host",
		"/usr/lib64",
	)
	if err != nil {
		t.Fatal(err)
	}
	if l.ldconfigPath != "/sbin/ldconfig" || l.inRoot != "/container" ||
		!l.isDebianLikeHost || !reflect.DeepEqual(l.directories, []string{"/usr/lib64"}) {
		t.Fatalf("unexpected config: %+v", l)
	}
}

func TestEnsureLdsoconfFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ld.so.conf")
	if err := ensureLdsoconfFile(path, "/etc/ld.so.conf.d"); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(content), "include /etc/ld.so.conf.d/*.conf") {
		t.Fatalf("unexpected content: %q", content)
	}
}
