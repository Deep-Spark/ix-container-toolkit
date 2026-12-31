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

package crio

import (
	"fmt"
	"strings"

	"gitee.com/deep-spark/ix-container-runtime/pkg/config/engine"
	"github.com/pelletier/go-toml"
)

// Config represents the cri-o config
type Config struct {
	*toml.Tree
}

var _ engine.Interface = (*Config)(nil)

const defaultIluvatarRuntimeRoot = "/run/iluvatar"

// New creates a cri-o config with the specified options
func New(opts ...Option) (engine.Interface, error) {
	b := &builder{}
	for _, opt := range opts {
		opt(b)
	}

	return b.build()
}

// AddRuntime adds a new runtime to the crio config
func (c *Config) AddRuntime(name string, path string, setAsDefault bool, _ ...map[string]interface{}) error {
	return c.addRuntimeFrom(c, name, path, setAsDefault)
}

func (c *Config) addRuntimeFrom(template *Config, name string, path string, setAsDefault bool) error {
	if c == nil || c.Tree == nil {
		return fmt.Errorf("config is nil")
	}

	config := *c.Tree

	if options := template.runtimeOptionsTree(); options != nil {
		config.SetPath([]string{"crio", "runtime", "runtimes", name}, options)
	}

	config.SetPath([]string{"crio", "runtime", "runtimes", name, "runtime_path"}, path)
	config.SetPath([]string{"crio", "runtime", "runtimes", name, "runtime_type"}, "oci")
	config.SetPath([]string{"crio", "runtime", "runtimes", name, "runtime_root"}, defaultIluvatarRuntimeRoot)

	if setAsDefault {
		config.SetPath([]string{"crio", "runtime", "default_runtime"}, name)
	}

	*c.Tree = config
	return nil
}

func (c *Config) runtimeOptionsTree() *toml.Tree {
	if c == nil || c.Tree == nil {
		return nil
	}

	candidates := []string{}
	if defaultRuntime := c.DefaultRuntime(); isLowLevelRuntime(defaultRuntime) {
		candidates = append(candidates, defaultRuntime)
	}
	candidates = append(candidates, "runc", "crun")

	seen := make(map[string]bool, len(candidates))
	for _, name := range candidates {
		if seen[name] {
			continue
		}
		seen[name] = true
		if tree := runtimeTree(c, name); tree != nil {
			return tree
		}
	}
	return nil
}

func isLowLevelRuntime(name string) bool {
	if name == "" {
		return false
	}
	return !strings.HasPrefix(name, "iluvatar")
}

func runtimeTree(c *Config, name string) *toml.Tree {
	if c == nil || c.Tree == nil {
		return nil
	}
	runc, ok := c.GetPath([]string{"crio", "runtime", "runtimes", name}).(*toml.Tree)
	if !ok || runc == nil {
		return nil
	}
	copied, err := toml.Load(runc.String())
	if err != nil {
		return runc
	}
	return copied
}

// Set sets a top-level cri-o option.
func (c *Config) Set(key string, value interface{}) {
	if c == nil || c.Tree == nil {
		return
	}
	config := *c.Tree
	config.Set(key, value)
	*c.Tree = config
}

// Save writes the config to the specified path
func (c Config) Save(path string) (int64, error) {
	config := c.Tree
	output, err := config.Marshal()
	if err != nil {
		return 0, fmt.Errorf("unable to convert to TOML: %v", err)
	}

	n, err := engine.Config(path).Write(output)
	return int64(n), err
}

// DefaultRuntime returns the default runtime for the cri-o config
func (c *Config) DefaultRuntime() string {
	if c == nil || c.Tree == nil {
		return ""
	}
	if runtime, ok := c.GetPath([]string{"crio", "runtime", "default_runtime"}).(string); ok {
		return runtime
	}
	return ""
}

// EnableCDI is a no-op for CRI-O since CDI is enabled where supported.
func (c *Config) EnableCDI() {}

// RemoveRuntime removes a runtime from the cri-o config
func (c *Config) RemoveRuntime(name string) error {
	if c == nil {
		return nil
	}

	config := *c.Tree
	if runtime, ok := config.GetPath([]string{"crio", "runtime", "default_runtime"}).(string); ok {
		if runtime == name {
			config.DeletePath([]string{"crio", "runtime", "default_runtime"})
		}
	}

	runtimeClassPath := []string{"crio", "runtime", "runtimes", name}
	config.DeletePath(runtimeClassPath)
	for i := 0; i < len(runtimeClassPath); i++ {
		remainingPath := runtimeClassPath[:len(runtimeClassPath)-i]
		if entry, ok := config.GetPath(remainingPath).(*toml.Tree); ok {
			if len(entry.Keys()) != 0 {
				break
			}
			config.DeletePath(remainingPath)
		}
	}

	*c.Tree = config
	return nil
}
