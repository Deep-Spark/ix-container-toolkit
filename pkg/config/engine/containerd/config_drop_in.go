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
	"path/filepath"

	"gitee.com/deep-spark/ix-container-runtime/internal/logger"
	"gitee.com/deep-spark/ix-container-runtime/pkg/config/engine"
)

// ConfigWithDropIn is a pair of containerd configs: the on-disk top-level
// file (imports only) and an in-memory drop-in that holds runtime changes.
type ConfigWithDropIn struct {
	logger         logger.Interface
	topLevelConfig *topLevelConfig
	engine.Interface
}

var _ engine.Interface = (*ConfigWithDropIn)(nil)

// AddRuntime adds the named runtime into the drop-in (which already carries a
// copy of the source CRI plugin), cloning runc options from the top-level
// config when available.
func (c *ConfigWithDropIn) AddRuntime(name string, path string, setAsDefault bool, configOverrides ...map[string]interface{}) error {
	dest, ok := c.Interface.(*Config)
	if !ok {
		return c.Interface.AddRuntime(name, path, setAsDefault, configOverrides...)
	}
	var template *Config
	if c.topLevelConfig != nil {
		template = c.topLevelConfig.config
	}
	return dest.addRuntimeFrom(template, name, path, setAsDefault, configOverrides...)
}

type topLevelConfig struct {
	logger                 logger.Interface
	path                   string
	containerToHostPathMap map[string]string
	config                 *Config
}

// NewConfigWithDropIn wraps dest so Save writes the drop-in and updates imports
// on the top-level config. containerToHostPathMap remaps container paths to host
// paths when writing imports into the host-visible top-level config.
func NewConfigWithDropIn(log logger.Interface, topLevelConfigPath string, containerToHostPathMap map[string]string, tlConfig *Config, dropInConfig engine.Interface) *ConfigWithDropIn {
	if log == nil {
		log = logger.New()
	}
	return &ConfigWithDropIn{
		logger: log,
		topLevelConfig: &topLevelConfig{
			logger:                 log,
			path:                   topLevelConfigPath,
			containerToHostPathMap: containerToHostPathMap,
			config:                 tlConfig,
		},
		Interface: dropInConfig,
	}
}

// Save writes the drop-in config, then ensures the top-level file imports it.
func (c *ConfigWithDropIn) Save(dropInPath string) (int64, error) {
	if dropInPath == engine.SaveToSTDOUT {
		c.logger.Infof("Drop-in config:")
	}
	bytesWritten, err := c.Interface.Save(dropInPath)
	if err != nil {
		return 0, err
	}

	switch {
	case bytesWritten == 0:
		c.topLevelConfig.simplify(dropInPath)
	case bytesWritten > 0:
		c.topLevelConfig.ensureImports(dropInPath)
	}

	if _, err := c.topLevelConfig.Save(dropInPath); err != nil {
		return 0, fmt.Errorf("failed to save top-level config: %w", err)
	}

	return bytesWritten, nil
}

// RemoveRuntime removes the runtime from both configs.
func (c *ConfigWithDropIn) RemoveRuntime(name string) error {
	if err := c.topLevelConfig.config.RemoveRuntime(name); err != nil {
		return err
	}
	return c.Interface.RemoveRuntime(name)
}

func (c *topLevelConfig) Save(dropInPath string) (int64, error) {
	saveToPath := c.path
	if dropInPath == engine.SaveToSTDOUT {
		saveToPath = engine.SaveToSTDOUT
		c.logger.Infof("Top-level config:")
	}
	return c.config.Save(saveToPath)
}

func (c *topLevelConfig) simplify(dropInFilename string) {
	c.removeImports(dropInFilename)
	c.removeVersion()
}

func (c *topLevelConfig) removeImports(dropInFilename string) {
	if c.config == nil || c.config.Tree == nil {
		return
	}
	if len(c.config.Keys()) != 2 {
		return
	}
	if c.config.Get("version") == nil || c.config.Get("imports") == nil {
		return
	}

	currentImports := c.getCurrentImports()
	if len(currentImports) != 1 {
		return
	}

	requiredImport := c.importPattern(dropInFilename)
	if currentImports[0] != requiredImport {
		return
	}
	_ = c.config.Delete("imports")
}

func (c *topLevelConfig) importPattern(dropInFilename string) string {
	if dropInFilename == engine.SaveToSTDOUT {
		return "/etc/containerd/conf.d/*.toml"
	}
	return c.asHostPath(filepath.Dir(dropInFilename)) + "/*.toml"
}

func (c *topLevelConfig) asHostPath(path string) string {
	if c.containerToHostPathMap == nil {
		return path
	}
	if hostPath, ok := c.containerToHostPathMap[path]; ok {
		return hostPath
	}
	return path
}

func (c *topLevelConfig) removeVersion() {
	if c.config == nil || c.config.Tree == nil {
		return
	}
	if len(c.config.Keys()) > 1 {
		return
	}
	if c.config.Get("version") == nil {
		return
	}
	_ = c.config.Delete("version")
}

func (c *topLevelConfig) getCurrentImports() []string {
	if c.config == nil || c.config.Tree == nil {
		return nil
	}
	rawImports := c.config.Get("imports")
	if rawImports == nil {
		return nil
	}

	if importsStringSlice, ok := rawImports.([]string); ok {
		return importsStringSlice
	}

	importsAnySlice, ok := rawImports.([]interface{})
	if !ok {
		return nil
	}
	var importsStringSlice []string
	for _, importAny := range importsAnySlice {
		importString, ok := importAny.(string)
		if !ok {
			continue
		}
		importsStringSlice = append(importsStringSlice, importString)
	}
	return importsStringSlice
}

func (c *topLevelConfig) ensureImports(dropInFilename string) {
	if c.config == nil || c.config.Tree == nil {
		return
	}
	config := c.config.Tree
	currentImports := c.getCurrentImports()

	requiredImport := c.importPattern(dropInFilename)
	for _, currentImport := range currentImports {
		if currentImport == requiredImport {
			return
		}
	}

	currentImports = append(currentImports, requiredImport)

	if len(config.Keys()) == 0 {
		config.Set("version", c.config.Version)
	}
	config.Set("imports", currentImports)
}
