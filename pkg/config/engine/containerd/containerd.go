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
	"github.com/pelletier/go-toml"

	"gitee.com/deep-spark/ix-container-runtime/pkg/config/engine"
)

const (
	defaultConfigVersion = 2
	defaultRuntimeType   = "io.containerd.runc.v2"

	criPluginLegacy    = "cri"
	criPluginGrpcV1    = "io.containerd.grpc.v1.cri"
	criPluginV1Runtime = "io.containerd.cri.v1.runtime"
)

// Config represents the containerd config
type Config struct {
	*toml.Tree
	RuntimeType           string
	UseDefaultRuntimeName bool
	ContainerAnnotations  []string
	PodAnnotations        []string
	Version               int64
	CRIRuntimePluginName  string
}

var _ engine.Interface = (*Config)(nil)

// New creates a containerd config with the specified options
func New(opts ...Option) (engine.Interface, error) {
	b := &builder{
		configVersion: defaultConfigVersion,
		runtimeType:   defaultRuntimeType,
	}
	for _, opt := range opts {
		opt(b)
	}

	return b.build()
}

// getBaseDropInConfigTree returns the base tree for a drop-in config file.
// Older containerd versions (e.g. 1.7) merge plugins by key instead of deep
// merge, so the drop-in must duplicate the entire CRI plugin section from the
// source config to avoid dropping settings such as runc (containerd#5837;
// fixed in containerd 2.1+). Applied for all drop-in paths (config schema >= 2).
func getBaseDropInConfigTree(source *Config) *toml.Tree {
	base, _ := toml.TreeFromMap(map[string]interface{}{})
	if base == nil {
		base, _ = toml.Load("")
	}
	if source == nil {
		return base
	}
	if source.Version != 0 {
		base.Set("version", source.Version)
	}
	if source.Tree == nil || source.CRIRuntimePluginName == "" {
		return base
	}
	criPlugin, ok := source.GetPath([]string{"plugins", source.CRIRuntimePluginName}).(*toml.Tree)
	if !ok || criPlugin == nil {
		return base
	}
	// Deep-copy so later edits to the drop-in do not mutate the source tree.
	copied, err := toml.Load(criPlugin.String())
	if err != nil || copied == nil {
		return base
	}
	base.SetPath([]string{"plugins", source.CRIRuntimePluginName}, copied)
	return base
}
