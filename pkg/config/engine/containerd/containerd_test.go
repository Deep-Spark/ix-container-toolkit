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

package containerd

import (
	"strings"
	"testing"

	"github.com/pelletier/go-toml"
)

func TestGetBaseDropInConfigTree(t *testing.T) {
	testCases := []struct {
		description      string
		sourceTOML       string
		version          int64
		criPlugin        string
		wantVersion      int64
		wantInDropIn     []string
		wantNotInDropIn  []string
		wantPluginKeys   []string // plugins.* keys that must exist
		wantNoPluginKeys []string // plugins.* keys that must not exist
	}{
		{
			description: "nil source yields empty tree",
			wantVersion: 0,
		},
		{
			description: "version only when CRI plugin missing",
			sourceTOML: `
version = 2
[plugins]
  [plugins."io.containerd.snapshotter.v1.overlayfs"]
    root_path = "/var/lib/containerd/io.containerd.snapshotter.v1.overlayfs"
`,
			version:          2,
			criPlugin:        criPluginGrpcV1,
			wantVersion:      2,
			wantNotInDropIn:  []string{"overlayfs", "root_path"},
			wantNoPluginKeys: []string{criPluginGrpcV1, "io.containerd.snapshotter.v1.overlayfs"},
		},
		{
			description: "v2 copies full CRI plugin only",
			sourceTOML: `
version = 2

[plugins]

  [plugins."io.containerd.internal.v1.opt"]
    path = "/opt/containerd"

  [plugins."io.containerd.snapshotter.v1.overlayfs"]
    root_path = "/var/lib/containerd/io.containerd.snapshotter.v1.overlayfs"

  [plugins."io.containerd.grpc.v1.cri"]
    sandbox_image = "registry.k8s.io/pause:3.9"
    enable_cdi = false

    [plugins."io.containerd.grpc.v1.cri".containerd]
      default_runtime_name = "runc"

      [plugins."io.containerd.grpc.v1.cri".containerd.runtimes.runc]
        runtime_type = "io.containerd.runc.v2"
        [plugins."io.containerd.grpc.v1.cri".containerd.runtimes.runc.options]
          SystemdCgroup = true
`,
			version:   2,
			criPlugin: criPluginGrpcV1,
			wantVersion: 2,
			wantInDropIn: []string{
				`sandbox_image = "registry.k8s.io/pause:3.9"`,
				`default_runtime_name = "runc"`,
				`runtimes.runc`,
				`SystemdCgroup = true`,
				`[plugins."io.containerd.grpc.v1.cri"]`,
			},
			wantNotInDropIn: []string{
				`io.containerd.internal.v1.opt`,
				`io.containerd.snapshotter.v1.overlayfs`,
				`/opt/containerd`,
			},
			wantPluginKeys:   []string{criPluginGrpcV1},
			wantNoPluginKeys: []string{"io.containerd.internal.v1.opt", "io.containerd.snapshotter.v1.overlayfs"},
		},
		{
			description: "v3+ copies full cri.v1.runtime plugin only",
			sourceTOML: `
version = 3

[plugins]

  [plugins."io.containerd.internal.v1.opt"]
    path = "/opt/containerd"

  [plugins."io.containerd.snapshotter.v1.overlayfs"]
    root_path = "/var/lib/containerd/io.containerd.snapshotter.v1.overlayfs"

  [plugins."io.containerd.cri.v1.runtime"]
    sandbox_image = "registry.k8s.io/pause:3.10"
    enable_cdi = false
    disable_hugetlb_controller = true

    [plugins."io.containerd.cri.v1.runtime".cni]
      bin_dirs = ["/opt/cni/bin"]
      conf_dir = "/etc/cni/net.d"

    [plugins."io.containerd.cri.v1.runtime".containerd]
      default_runtime_name = "runc"

      [plugins."io.containerd.cri.v1.runtime".containerd.runtimes.runc]
        runtime_type = "io.containerd.runc.v2"
        [plugins."io.containerd.cri.v1.runtime".containerd.runtimes.runc.options]
          SystemdCgroup = true
`,
			version:   3,
			criPlugin: criPluginV1Runtime,
			wantVersion: 3,
			wantInDropIn: []string{
				`sandbox_image = "registry.k8s.io/pause:3.10"`,
				`default_runtime_name = "runc"`,
				`runtimes.runc`,
				`disable_hugetlb_controller`,
				`[plugins."io.containerd.cri.v1.runtime".cni]`,
				`bin_dirs = ["/opt/cni/bin"]`,
				`[plugins."io.containerd.cri.v1.runtime"]`,
			},
			wantNotInDropIn: []string{
				`io.containerd.internal.v1.opt`,
				`io.containerd.snapshotter.v1.overlayfs`,
				`/opt/containerd`,
			},
			wantPluginKeys:   []string{criPluginV1Runtime},
			wantNoPluginKeys: []string{"io.containerd.internal.v1.opt", "io.containerd.snapshotter.v1.overlayfs"},
		},
		{
			description: "empty CRIRuntimePluginName skips plugin copy but keeps version",
			sourceTOML: `
version = 2
[plugins."io.containerd.grpc.v1.cri"]
  sandbox_image = "registry.k8s.io/pause:3.9"
`,
			version:         2,
			criPlugin:       "",
			wantVersion:     2,
			wantNotInDropIn: []string{"sandbox_image", "io.containerd.grpc.v1.cri"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.description, func(t *testing.T) {
			var source *Config
			if tc.sourceTOML != "" {
				tree, err := toml.Load(tc.sourceTOML)
				if err != nil {
					t.Fatal(err)
				}
				source = &Config{
					Tree:                 tree,
					Version:              tc.version,
					CRIRuntimePluginName: tc.criPlugin,
				}
			}

			got := getBaseDropInConfigTree(source)
			if got == nil {
				t.Fatal("expected non-nil drop-in tree")
			}

			if tc.wantVersion == 0 {
				if got.Get("version") != nil {
					t.Fatalf("expected no version, got %v", got.Get("version"))
				}
			} else {
				v, ok := got.Get("version").(int64)
				if !ok || v != tc.wantVersion {
					t.Fatalf("version: got %v (%T), want %d", got.Get("version"), got.Get("version"), tc.wantVersion)
				}
			}

			out := got.String()
			for _, want := range tc.wantInDropIn {
				if !strings.Contains(out, want) {
					t.Fatalf("drop-in missing %q:\n%s", want, out)
				}
			}
			for _, notWant := range tc.wantNotInDropIn {
				if strings.Contains(out, notWant) {
					t.Fatalf("drop-in must not contain %q:\n%s", notWant, out)
				}
			}

			for _, key := range tc.wantPluginKeys {
				if got.GetPath([]string{"plugins", key}) == nil {
					t.Fatalf("expected plugins.%q in drop-in:\n%s", key, out)
				}
			}
			for _, key := range tc.wantNoPluginKeys {
				if got.GetPath([]string{"plugins", key}) != nil {
					t.Fatalf("plugins.%q must not be in drop-in:\n%s", key, out)
				}
			}
		})
	}
}

func TestGetBaseDropInConfigTreeDeepCopy(t *testing.T) {
	sourceTOML := `
version = 2

[plugins."io.containerd.grpc.v1.cri"]
  sandbox_image = "registry.k8s.io/pause:3.9"

  [plugins."io.containerd.grpc.v1.cri".containerd]
    default_runtime_name = "runc"
`
	tree, err := toml.Load(sourceTOML)
	if err != nil {
		t.Fatal(err)
	}
	source := &Config{
		Tree:                 tree,
		Version:              2,
		CRIRuntimePluginName: criPluginGrpcV1,
	}

	dropIn := getBaseDropInConfigTree(source)
	dropIn.SetPath([]string{"plugins", criPluginGrpcV1, "sandbox_image"}, "mutated:pause")
	dropIn.SetPath([]string{"plugins", criPluginGrpcV1, "containerd", "default_runtime_name"}, "iluvatar")

	srcImage, _ := source.GetPath([]string{"plugins", criPluginGrpcV1, "sandbox_image"}).(string)
	if srcImage != "registry.k8s.io/pause:3.9" {
		t.Fatalf("source sandbox_image mutated: got %q", srcImage)
	}
	srcRuntime, _ := source.GetPath([]string{"plugins", criPluginGrpcV1, "containerd", "default_runtime_name"}).(string)
	if srcRuntime != "runc" {
		t.Fatalf("source default_runtime_name mutated: got %q", srcRuntime)
	}
}
