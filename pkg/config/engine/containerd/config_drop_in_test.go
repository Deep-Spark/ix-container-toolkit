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
	"testing"

	"github.com/pelletier/go-toml"
)

func TestEnsureImports(t *testing.T) {
	testCases := []struct {
		description     string
		configMap       map[string]interface{}
		pathMap         map[string]string
		dropInPath      string
		expectedImports []string
	}{
		{
			description:     "empty",
			dropInPath:      "/another/path/file.toml",
			expectedImports: []string{"/another/path/*.toml"},
		},
		{
			description: "existing imports as string slice",
			configMap: map[string]interface{}{
				"imports": []string{"/foo/bar/*.toml"},
			},
			dropInPath:      "/another/path/file.toml",
			expectedImports: []string{"/foo/bar/*.toml", "/another/path/*.toml"},
		},
		{
			description: "existing imports as any slice",
			configMap: map[string]interface{}{
				"imports": []interface{}{"/foo/bar/*.toml"},
			},
			dropInPath:      "/another/path/file.toml",
			expectedImports: []string{"/foo/bar/*.toml", "/another/path/*.toml"},
		},
		{
			description: "container path remapped to host path",
			pathMap: map[string]string{
				"/runtime/drop-in-config-dir": "/etc/containerd/conf.d",
			},
			dropInPath:      "/runtime/drop-in-config-dir/99-iluvatar.toml",
			expectedImports: []string{"/etc/containerd/conf.d/*.toml"},
		},
		{
			description: "existing host import plus remapped container path",
			configMap: map[string]interface{}{
				"imports": []string{"/etc/containerd/conf.d/*.toml"},
			},
			pathMap: map[string]string{
				"/runtime/drop-in-config-dir": "/etc/containerd/conf.d",
			},
			dropInPath:      "/runtime/drop-in-config-dir/99-iluvatar.toml",
			expectedImports: []string{"/etc/containerd/conf.d/*.toml"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.description, func(t *testing.T) {
			tree, err := toml.TreeFromMap(tc.configMap)
			if err != nil {
				t.Fatal(err)
			}
			cut := topLevelConfig{
				containerToHostPathMap: tc.pathMap,
				config: &Config{
					Tree: tree,
				},
			}

			cut.ensureImports(tc.dropInPath)
			got := cut.getCurrentImports()
			if len(got) != len(tc.expectedImports) {
				t.Fatalf("imports length: got %#v want %#v", got, tc.expectedImports)
			}
			for i := range got {
				if got[i] != tc.expectedImports[i] {
					t.Fatalf("imports[%d]: got %q want %q (full %#v)", i, got[i], tc.expectedImports[i], got)
				}
			}
		})
	}
}
