package configure

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfigureCDIEnabledDocker(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "daemon.json")

	err := ConfigureRuntime(config{
		runtime:        "docker",
		configFilePath: path,
		cdiEnabled:     true,
		path:           "/usr/local/bin/ix-container-runtime",
	})
	if err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var parsed map[string]interface{}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatal(err)
	}
	features, ok := parsed["features"].(map[string]interface{})
	if !ok {
		t.Fatalf("missing features in %s", raw)
	}
	if features["cdi"] != true {
		t.Fatalf("features.cdi: got %#v", features["cdi"])
	}
	runtimes, ok := parsed["runtimes"].(map[string]interface{})
	if !ok {
		t.Fatalf("missing runtimes in %s", raw)
	}
	if _, ok := runtimes["iluvatar"]; !ok {
		t.Fatalf("missing iluvatar runtime in %s", raw)
	}
}

func TestConfigureDockerRejectsDropIn(t *testing.T) {
	dir := t.TempDir()
	err := ConfigureRuntime(config{
		runtime:          "docker",
		configFilePath:   filepath.Join(dir, "daemon.json"),
		dropInConfigPath: filepath.Join(dir, "drop-in.toml"),
		path:             "/usr/local/bin/ix-container-runtime",
	})
	if err == nil {
		t.Fatal("expected error for docker drop-in")
	}
	if !strings.Contains(err.Error(), "does not support drop-in") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestConfigureCDIEnabledContainerd(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	dropIn := filepath.Join(dir, "conf.d", "99-iluvatar.toml")
	initial := `version = 2

[plugins]
  [plugins."io.containerd.grpc.v1.cri"]
    [plugins."io.containerd.grpc.v1.cri".containerd]
      default_runtime_name = "runc"
`
	if err := os.WriteFile(path, []byte(initial), 0o644); err != nil {
		t.Fatal(err)
	}

	err := ConfigureRuntime(config{
		runtime:          "containerd",
		configFilePath:   path,
		dropInConfigPath: dropIn,
		cdiEnabled:       true,
		path:             "/usr/local/bin/ix-container-runtime",
	})
	if err != nil {
		t.Fatal(err)
	}

	mainRaw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	mainOut := string(mainRaw)
	if !strings.Contains(mainOut, "imports") {
		t.Fatalf("expected imports in main config:\n%s", mainOut)
	}
	if strings.Contains(mainOut, "runtimes.iluvatar") {
		t.Fatalf("did not expect iluvatar in main config:\n%s", mainOut)
	}

	raw, err := os.ReadFile(dropIn)
	if err != nil {
		t.Fatal(err)
	}
	out := string(raw)
	if !strings.Contains(out, "enable_cdi") {
		t.Fatalf("expected enable_cdi in:\n%s", out)
	}
	if !strings.Contains(out, "true") {
		t.Fatalf("expected enable_cdi true in:\n%s", out)
	}
	if !strings.Contains(out, `runtimes.iluvatar`) {
		t.Fatalf("expected iluvatar runtime in:\n%s", out)
	}
	if !strings.Contains(out, `pod_annotations = ["cdi.k8s.io/*"]`) && !strings.Contains(out, "cdi.k8s.io/*") {
		t.Fatalf("expected pod_annotations on iluvatar in:\n%s", out)
	}
	if !strings.Contains(out, `container_annotations`) {
		t.Fatalf("expected container_annotations on iluvatar in:\n%s", out)
	}
	if !strings.Contains(out, `default_runtime_name = "runc"`) {
		t.Fatalf("drop-in must copy existing default_runtime_name for merge safety:\n%s", out)
	}
}

func TestConfigureCDIEnabledContainerdV3RuntimePlugin(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	dropIn := filepath.Join(dir, "conf.d", "99-iluvatar.toml")
	initial := `version = 3

[plugins]
  [plugins."io.containerd.cri.v1.runtime"]
    [plugins."io.containerd.cri.v1.runtime".containerd]
      default_runtime_name = "runc"

      [plugins."io.containerd.cri.v1.runtime".containerd.runtimes]
        [plugins."io.containerd.cri.v1.runtime".containerd.runtimes.runc]
          runtime_type = "io.containerd.runc.v2"
          [plugins."io.containerd.cri.v1.runtime".containerd.runtimes.runc.options]
            BinaryName = ""
`
	if err := os.WriteFile(path, []byte(initial), 0o644); err != nil {
		t.Fatal(err)
	}

	err := ConfigureRuntime(config{
		runtime:          "containerd",
		configFilePath:   path,
		dropInConfigPath: dropIn,
		cdiEnabled:       true,
		path:             "/usr/local/bin/ix-container-runtime",
	})
	if err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(dropIn)
	if err != nil {
		t.Fatal(err)
	}
	out := string(raw)
	if !strings.Contains(out, `[plugins."io.containerd.cri.v1.runtime"]`) {
		t.Fatalf("expected cri.v1.runtime plugin in:\n%s", out)
	}
	if !strings.Contains(out, `[plugins."io.containerd.cri.v1.runtime".containerd.runtimes.iluvatar]`) {
		t.Fatalf("expected iluvatar runtime under cri.v1.runtime in:\n%s", out)
	}
	if !strings.Contains(out, `pod_annotations = ["cdi.k8s.io/*"]`) && !strings.Contains(out, "cdi.k8s.io/*") {
		t.Fatalf("expected pod_annotations in:\n%s", out)
	}
	if !strings.Contains(out, `container_annotations`) {
		t.Fatalf("expected container_annotations in:\n%s", out)
	}
	if !strings.Contains(out, `BinaryName = "/usr/local/bin/ix-container-runtime"`) {
		t.Fatalf("expected BinaryName in:\n%s", out)
	}
	if !strings.Contains(out, `runtimes.runc`) {
		t.Fatalf("drop-in must copy runc for merge safety:\n%s", out)
	}
}

func TestConfigureContainerdDropInCopiesCRIPlugin(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	dropIn := filepath.Join(dir, "conf.d", "99-iluvatar.toml")
	initial := `version = 3

[plugins]

  [plugins."io.containerd.cri.v1.runtime"]
    cdi_spec_dirs = ["/etc/cdi", "/var/run/cdi"]
    disable_hugetlb_controller = true
    enable_cdi = false
    enable_unprivileged_icmp = true
    enable_unprivileged_ports = true

    [plugins."io.containerd.cri.v1.runtime".cni]
      bin_dir = ""
      bin_dirs = ["/opt/cni/bin"]
      conf_dir = "/etc/cni/net.d"
      max_conf_num = 1

    [plugins."io.containerd.cri.v1.runtime".containerd]
      default_runtime_name = "runc"

      [plugins."io.containerd.cri.v1.runtime".containerd.runtimes.runc]
        runtime_type = "io.containerd.runc.v2"
        [plugins."io.containerd.cri.v1.runtime".containerd.runtimes.runc.options]
          SystemdCgroup = true
          BinaryName = ""
`
	if err := os.WriteFile(path, []byte(initial), 0o644); err != nil {
		t.Fatal(err)
	}

	err := ConfigureRuntime(config{
		runtime:          "containerd",
		configFilePath:   path,
		dropInConfigPath: dropIn,
		cdiEnabled:       true,
		path:             "/usr/local/bin/ix-container-runtime",
	})
	if err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(dropIn)
	if err != nil {
		t.Fatal(err)
	}
	out := string(raw)
	if !strings.Contains(out, "version = 3") {
		t.Fatalf("expected version in drop-in:\n%s", out)
	}
	if !strings.Contains(out, "enable_cdi") || !strings.Contains(out, "true") {
		t.Fatalf("expected enable_cdi true in drop-in:\n%s", out)
	}
	if !strings.Contains(out, `[plugins."io.containerd.cri.v1.runtime".containerd.runtimes.iluvatar]`) {
		t.Fatalf("expected iluvatar runtime in drop-in:\n%s", out)
	}
	if !strings.Contains(out, "SystemdCgroup = true") {
		t.Fatalf("expected runc options cloned onto iluvatar:\n%s", out)
	}

	// Drop-in must carry the full CRI plugin so replace-by-key import merges keep runc/CNI/etc.
	for _, required := range []string{
		`disable_hugetlb_controller`,
		`enable_unprivileged_icmp`,
		`cdi_spec_dirs`,
		`[plugins."io.containerd.cri.v1.runtime".cni]`,
		`runtimes.runc`,
		`default_runtime_name = "runc"`,
		`bin_dirs = ["/opt/cni/bin"]`,
	} {
		if !strings.Contains(out, required) {
			t.Fatalf("drop-in must contain copied CRI setting %q:\n%s", required, out)
		}
	}

	mainRaw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	mainOut := string(mainRaw)
	if !strings.Contains(mainOut, `bin_dirs = ["/opt/cni/bin"]`) {
		t.Fatalf("main config CNI must be unchanged except imports:\n%s", mainOut)
	}
	if !strings.Contains(mainOut, `default_runtime_name = "runc"`) {
		t.Fatalf("main config default runtime must be unchanged:\n%s", mainOut)
	}
	if strings.Contains(mainOut, `runtimes.iluvatar`) {
		t.Fatalf("did not expect iluvatar in main config:\n%s", mainOut)
	}
}

func TestConfigureContainerdDropInCreatesMainConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "etc", "containerd", "config.toml")
	dropIn := filepath.Join(dir, "etc", "containerd", "conf.d", "99-iluvatar.toml")

	err := ConfigureRuntime(config{
		runtime:          "containerd",
		configFilePath:   path,
		dropInConfigPath: dropIn,
		path:             "/usr/local/bin/ix-container-runtime",
	})
	if err != nil {
		t.Fatal(err)
	}

	mainRaw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	mainOut := string(mainRaw)
	if !strings.Contains(mainOut, "version = 2") {
		t.Fatalf("expected version in new main config:\n%s", mainOut)
	}
	if !strings.Contains(mainOut, filepath.Dir(dropIn)+"/*.toml") {
		t.Fatalf("expected import glob in:\n%s", mainOut)
	}

	dropRaw, err := os.ReadFile(dropIn)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(dropRaw), `runtimes.iluvatar`) {
		t.Fatalf("expected iluvatar in drop-in:\n%s", dropRaw)
	}
}

func TestConfigureContainerdAppendsImports(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	dropIn := filepath.Join(dir, "conf.d", "99-iluvatar.toml")
	initial := `version = 2
imports = ["/foo/bar/*.toml"]
`
	if err := os.WriteFile(path, []byte(initial), 0o644); err != nil {
		t.Fatal(err)
	}

	err := ConfigureRuntime(config{
		runtime:          "containerd",
		configFilePath:   path,
		dropInConfigPath: dropIn,
		path:             "/usr/local/bin/ix-container-runtime",
	})
	if err != nil {
		t.Fatal(err)
	}

	mainRaw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	mainOut := string(mainRaw)
	if !strings.Contains(mainOut, `/foo/bar/*.toml`) {
		t.Fatalf("expected existing import preserved:\n%s", mainOut)
	}
	if !strings.Contains(mainOut, filepath.Dir(dropIn)+"/*.toml") {
		t.Fatalf("expected drop-in import appended:\n%s", mainOut)
	}
}

func TestConfigureContainerdAnnotationsIdempotent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	initial := `version = 2

[plugins]
  [plugins."io.containerd.grpc.v1.cri"]
    [plugins."io.containerd.grpc.v1.cri".containerd]
      default_runtime_name = "iluvatar"

      [plugins."io.containerd.grpc.v1.cri".containerd.runtimes.iluvatar]
        runtime_type = "io.containerd.runc.v2"
        pod_annotations = ["cdi.k8s.io/*"]
        container_annotations = ["cdi.k8s.io/*"]
        [plugins."io.containerd.grpc.v1.cri".containerd.runtimes.iluvatar.options]
          BinaryName = "/usr/local/bin/ix-container-runtime"
`
	if err := os.WriteFile(path, []byte(initial), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := config{
		runtime:        "containerd",
		configFilePath: path,
		cdiEnabled:     true,
		path:           "/usr/local/bin/ix-container-runtime",
	}
	for i := 0; i < 2; i++ {
		if err := ConfigureRuntime(cfg); err != nil {
			t.Fatalf("ConfigureRuntime #%d: %v", i+1, err)
		}
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	out := string(raw)
	if strings.Count(out, "cdi.k8s.io/*") != 2 {
		t.Fatalf("expected cdi.k8s.io/* once each for pod/container annotations, got:\n%s", out)
	}
	if strings.Contains(out, `["cdi.k8s.io/*", "cdi.k8s.io/*"]`) {
		t.Fatalf("duplicate annotation entries in:\n%s", out)
	}
}

func TestConfigureCrioDropIn(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "crio.conf")
	dropIn := filepath.Join(dir, "crio.conf.d", "99-iluvatar.toml")
	initial := `[crio.runtime]
default_runtime = "runc"

[crio.runtime.runtimes.runc]
runtime_path = "/usr/bin/runc"
runtime_type = "oci"
`
	if err := os.WriteFile(path, []byte(initial), 0o644); err != nil {
		t.Fatal(err)
	}

	err := ConfigureRuntime(config{
		runtime:          "crio",
		configFilePath:   path,
		dropInConfigPath: dropIn,
		setAsDefault:     true,
		cdiEnabled:       true,
		path:             "/usr/local/bin/ix-container-runtime",
	})
	if err != nil {
		t.Fatal(err)
	}

	mainRaw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(mainRaw), "iluvatar") {
		t.Fatalf("did not expect iluvatar in main crio.conf:\n%s", mainRaw)
	}

	raw, err := os.ReadFile(dropIn)
	if err != nil {
		t.Fatal(err)
	}
	out := string(raw)
	if !strings.Contains(out, "runtime_path") || !strings.Contains(out, "ix-container-runtime") {
		t.Fatalf("expected runtime_path in drop-in:\n%s", out)
	}
	if !strings.Contains(out, `default_runtime = "iluvatar"`) {
		t.Fatalf("expected default_runtime in drop-in:\n%s", out)
	}
}

func TestConfigureCrioDropInFromConfDOnly(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "crio.conf")
	dropIn := filepath.Join(dir, "crio.conf.d", "99-iluvatar.toml")
	confDir := filepath.Join(dir, "crio.conf.d")
	if err := os.MkdirAll(confDir, 0o755); err != nil {
		t.Fatal(err)
	}

	initial := `[crio.runtime]
default_runtime = "crun"

[crio.runtime.runtimes.crun]
runtime_path = "/usr/libexec/crio/crun"
runtime_root = "/run/crun"
monitor_path = "/usr/libexec/crio/conmon"
`
	if err := os.WriteFile(filepath.Join(confDir, "10-crio.conf"), []byte(initial), 0o644); err != nil {
		t.Fatal(err)
	}

	err := ConfigureRuntime(config{
		runtime:          "crio",
		configFilePath:   path,
		dropInConfigPath: dropIn,
		path:             "/usr/local/bin/ix-container-runtime",
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(path); err == nil {
		t.Fatalf("did not expect main crio.conf to be created")
	}

	raw, err := os.ReadFile(dropIn)
	if err != nil {
		t.Fatal(err)
	}
	out := string(raw)
	if !strings.Contains(out, "ix-container-runtime") {
		t.Fatalf("expected runtime_path in drop-in:\n%s", out)
	}
	if !strings.Contains(out, `monitor_path = "/usr/libexec/crio/conmon"`) {
		t.Fatalf("expected monitor_path copied from crun in drop-in:\n%s", out)
	}
	if !strings.Contains(out, `runtime_root = "/run/iluvatar"`) {
		t.Fatalf("expected dedicated iluvatar runtime_root in drop-in:\n%s", out)
	}
}

func TestConfigureCDIEnabledIgnoredForCrio(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "crio.conf")
	if err := os.WriteFile(path, []byte(""), 0o644); err != nil {
		t.Fatal(err)
	}

	err := ConfigureRuntime(config{
		runtime:        "crio",
		configFilePath: path,
		cdiEnabled:     true,
		path:           "/usr/local/bin/ix-container-runtime",
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestConfigureBackupRuntimeConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "daemon.json")
	if err := os.WriteFile(path, []byte(`{"runtimes":{}}`), 0o644); err != nil {
		t.Fatal(err)
	}

	err := ConfigureRuntime(config{
		runtime:          "docker",
		configFilePath:   path,
		dropInConfigPath: "",
		path:             "/usr/local/bin/ix-container-runtime",
	})
	if err != nil {
		t.Fatal(err)
	}

	matches, err := filepath.Glob(path + ".iluvatar-backup-*")
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 1 {
		t.Fatalf("expected one backup, got %v", matches)
	}
}

func TestConfigureRelativeDropInRejected(t *testing.T) {
	err := ConfigureRuntime(config{
		runtime:          "containerd",
		configFilePath:   "/tmp/config.toml",
		dropInConfigPath: "conf.d/99-iluvatar.toml",
		path:             "/usr/local/bin/ix-container-runtime",
	})
	if err == nil {
		t.Fatal("expected error for relative drop-in path")
	}
}
