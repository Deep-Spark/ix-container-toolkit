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
	"fmt"
	"os"

	"github.com/pelletier/go-toml"

	"gitee.com/deep-spark/ix-container-runtime/internal/logger"
	"gitee.com/deep-spark/ix-container-runtime/pkg/config/engine"
)

type builder struct {
	logger                 logger.Interface
	path                   string
	runtimeType            string
	useLegacyConfig        bool
	containerAnnotations   []string
	podAnnotations         []string
	configVersion          int
	dropIn                 bool
	containerToHostPathMap map[string]string
}

// Option defines a function that can be used to configure the config builder
type Option func(*builder)

// WithContainerPathAsHostPath maps a container path to the corresponding host
// path. Used so imports written into the host's config.toml use host paths
// (e.g. /etc/containerd/conf.d) instead of container mount paths
// (e.g. /runtime/drop-in-config-dir).
func WithContainerPathAsHostPath(containerPath string, hostPath string) Option {
	return func(b *builder) {
		if containerPath == "" || hostPath == "" || containerPath == hostPath {
			return
		}
		if b.containerToHostPathMap == nil {
			b.containerToHostPathMap = make(map[string]string)
		}
		b.containerToHostPathMap[containerPath] = hostPath
	}
}

// WithLogger sets the logger for the config builder
func WithLogger(log logger.Interface) Option {
	return func(b *builder) {
		b.logger = log
	}
}

// WithPath sets the path for the config builder
func WithPath(path string) Option {
	return func(b *builder) {
		b.path = path
	}
}

// WithRuntimeType sets the runtime type for the config builder
func WithRuntimeType(runtimeType string) Option {
	return func(b *builder) {
		b.runtimeType = runtimeType
	}
}

// WithUseLegacyConfig sets the useLegacyConfig flag for the config builder
func WithUseLegacyConfig(useLegacyConfig bool) Option {
	return func(b *builder) {
		b.useLegacyConfig = useLegacyConfig
	}
}

// WithContainerAnnotations sets the container annotations for the config builder
func WithContainerAnnotations(containerAnnotations ...string) Option {
	return func(b *builder) {
		b.containerAnnotations = containerAnnotations
	}
}

// WithPodAnnotations sets pod annotations for the config builder.
func WithPodAnnotations(podAnnotations ...string) Option {
	return func(b *builder) {
		b.podAnnotations = podAnnotations
	}
}

// WithConfigVersion sets the config version for the config builder
func WithConfigVersion(configVersion int) Option {
	return func(b *builder) {
		b.configVersion = configVersion
	}
}

// WithDropIn writes runtime settings to a drop-in file (v2+) and only
// updates imports in the top-level config. v1 configs ignore this and
// remain in-place.
func WithDropIn(dropIn bool) Option {
	return func(b *builder) {
		b.dropIn = dropIn
	}
}

func (b *builder) build() (engine.Interface, error) {
	if b.path == "" {
		return nil, fmt.Errorf("config path is empty")
	}

	config, err := b.loadConfig(b.path)
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %v", err)
	}
	config.RuntimeType = b.runtimeType
	config.UseDefaultRuntimeName = !b.useLegacyConfig
	config.ContainerAnnotations = b.containerAnnotations
	config.PodAnnotations = b.podAnnotations

	configVersion, err := b.parseVersion(config.Tree)
	if err != nil {
		return nil, fmt.Errorf("failed to parse config version: %v", err)
	}

	b.logger.Infof("Using config version: %v", configVersion)

	criRuntimePluginName, err := b.criRuntimePluginName(configVersion)
	if err != nil {
		return nil, fmt.Errorf("failed to get CRI runtime plugin name: %w", err)
	}
	b.logger.Infof("Using CRI runtime plugin name %q", criRuntimePluginName)

	config.CRIRuntimePluginName = criRuntimePluginName
	config.Version = configVersion
	switch configVersion {
	case 1:
		return (*ConfigV1)(config), nil
	// most supported version
	default:
		if !b.dropIn {
			return config, nil
		}
		return b.wrapDropIn(config), nil
	}

}

func (b *builder) wrapDropIn(source *Config) engine.Interface {
	dest := &Config{
		Tree:                  getBaseDropInConfigTree(source),
		RuntimeType:           source.RuntimeType,
		UseDefaultRuntimeName: source.UseDefaultRuntimeName,
		ContainerAnnotations:  source.ContainerAnnotations,
		PodAnnotations:        source.PodAnnotations,
		Version:               source.Version,
		CRIRuntimePluginName:  source.CRIRuntimePluginName,
	}
	topLevel, err := b.loadConfig(b.path)
	if err != nil || topLevel == nil {
		topLevel = source
	} else {
		topLevel.RuntimeType = source.RuntimeType
		topLevel.UseDefaultRuntimeName = source.UseDefaultRuntimeName
		topLevel.ContainerAnnotations = source.ContainerAnnotations
		topLevel.PodAnnotations = source.PodAnnotations
		topLevel.Version = source.Version
		topLevel.CRIRuntimePluginName = source.CRIRuntimePluginName
	}
	return NewConfigWithDropIn(b.logger, b.path, b.containerToHostPathMap, topLevel, dest)
}

func (b *builder) criRuntimePluginName(configVersion int64) (string, error) {
	switch configVersion {
	case 1:
		return criPluginLegacy, nil
	case 2:
		return criPluginGrpcV1, nil
	default:
		return criPluginV1Runtime, nil
	}
}

// loadConfig loads the containerd config from disk
func (b *builder) loadConfig(config string) (*Config, error) {
	info, err := os.Stat(config)
	if os.IsExist(err) && info.IsDir() {
		return nil, fmt.Errorf("config file is a directory")
	}

	if os.IsNotExist(err) {
		b.logger.Infof("Config file does not exist; using empty config")
		config = "/dev/null"
	} else {
		b.logger.Infof("Loading config from %v", config)
	}

	tomlConfig, err := toml.LoadFile(config)
	if err != nil {
		return nil, err
	}

	cfg := Config{
		Tree: tomlConfig,
	}
	return &cfg, nil
}

func (b *builder) parseVersion(c *toml.Tree) (int64, error) {
	if c == nil || len(c.Keys()) == 0 {
		// No config exists, or the config file is empty.
		if b.useLegacyConfig {
			// If a legacy config is explicitly requested, we default to a v1 config.
			return 1, nil
		}
		// Use the requested version.
		return int64(b.configVersion), nil
	}

	switch v := c.Get("version").(type) {
	case nil:
		return 1, nil
	case int64:
		return v, nil
	default:
		return -1, fmt.Errorf("unsupported type for version field: %v", v)
	}
}
