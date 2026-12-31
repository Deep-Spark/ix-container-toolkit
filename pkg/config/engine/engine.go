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

package engine

const (
	IluvatarRutimeName = "iluvatar"
	DefaultRuntimePath = "/usr/local/bin/ix-container-runtime"

	// SaveToSTDOUT writes the config to stdout instead of a file.
	SaveToSTDOUT = ""

	// DefaultCDIAnnotationPattern is the containerd CRI allowlist pattern for
	// Kubernetes CDI annotations (cdi.k8s.io/*). The installer writes this to
	// container_annotations; ix also writes pod_annotations so Pod-level CDI
	// requests reach the custom runtime OCI spec.
	DefaultCDIAnnotationPattern = "cdi.k8s.io/*"
)

// Interface defines the API for a runtime config updater.
type Interface interface {
	DefaultRuntime() string
	AddRuntime(string, string, bool, ...map[string]interface{}) error
	Set(string, interface{})
	RemoveRuntime(string) error
	Save(string) (int64, error)
	EnableCDI()
}
