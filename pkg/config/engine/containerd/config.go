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

	"github.com/pelletier/go-toml"

	"gitee.com/deep-spark/ix-container-runtime/pkg/config/engine"
)

// AddRuntime adds a runtime to the containerd config
func (c *Config) AddRuntime(name string, path string, setAsDefault bool, configOverrides ...map[string]interface{}) error {
	return c.addRuntimeFrom(c, name, path, setAsDefault, configOverrides...)
}

// addRuntimeFrom clones runc options from template (if present) onto name in c.
// template may be the full on-disk config while c is a minimal drop-in tree.
func (c *Config) addRuntimeFrom(template *Config, name string, path string, setAsDefault bool, configOverrides ...map[string]interface{}) error {
	if c == nil || c.Tree == nil {
		return fmt.Errorf("config is nil")
	}
	if template == nil || template.Tree == nil {
		template = c
	}
	config := *c.Tree
	config.Set("version", c.Version)

	if err := c.addRuntimeToPlugin(&config, template, c.CRIRuntimePluginName, name, path, setAsDefault, configOverrides...); err != nil {
		return err
	}

	*c.Tree = config
	return nil
}

func (c *Config) addRuntimeToPlugin(config *toml.Tree, template *Config, pluginName string, name string, path string, setAsDefault bool, configOverrides ...map[string]interface{}) error {
	templatePlugin := pluginName
	if template != nil && template.CRIRuntimePluginName != "" {
		templatePlugin = template.CRIRuntimePluginName
	}
	if template != nil && template.Tree != nil {
		if runc, ok := template.GetPath([]string{"plugins", templatePlugin, "containerd", "runtimes", "runc"}).(*toml.Tree); ok {
			runc, _ = toml.Load(runc.String())
			config.SetPath([]string{"plugins", pluginName, "containerd", "runtimes", name}, runc)
		}
	}

	if config.GetPath([]string{"plugins", pluginName, "containerd", "runtimes", name}) == nil {
		config.SetPath([]string{"plugins", pluginName, "containerd", "runtimes", name, "runtime_type"}, c.RuntimeType)
		config.SetPath([]string{"plugins", pluginName, "containerd", "runtimes", name, "runtime_root"}, "")
		config.SetPath([]string{"plugins", pluginName, "containerd", "runtimes", name, "runtime_engine"}, "")
		config.SetPath([]string{"plugins", pluginName, "containerd", "runtimes", name, "privileged_without_host_devices"}, false)
	}

	runtimeBase := []string{"plugins", pluginName, "containerd", "runtimes", name}
	if err := setRuntimeAnnotationList(config, append(runtimeBase, "container_annotations"), c.ContainerAnnotations); err != nil {
		return err
	}
	if err := setRuntimeAnnotationList(config, append(runtimeBase, "pod_annotations"), c.PodAnnotations); err != nil {
		return err
	}

	config.SetPath([]string{"plugins", pluginName, "containerd", "runtimes", name, "options", "BinaryName"}, path)

	if setAsDefault {
		config.SetPath([]string{"plugins", pluginName, "containerd", "default_runtime_name"}, name)
	}

	runtimeSubtree := subtreeAtPath(*config, "plugins", pluginName, "containerd", "runtimes", name)
	if err := runtimeSubtree.applyOverrides(configOverrides...); err != nil {
		return fmt.Errorf("failed to apply config overrides: %w", err)
	}

	return nil
}

// setRuntimeAnnotationList prepends extra patterns onto an existing annotation
// allowlist, matching ContainerAnnotations handling in AddRuntime.
// Entries are deduplicated (first occurrence wins) so repeated configure is idempotent.
func setRuntimeAnnotationList(config *toml.Tree, path []string, extra []string) error {
	if config == nil || len(extra) == 0 {
		return nil
	}
	annotations, err := getRuntimeAnnotations(config, path)
	if err != nil {
		return err
	}
	config.SetPath(path, uniqueStrings(append(extra, annotations...)))
	return nil
}

func uniqueStrings(in []string) []string {
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}

func getRuntimeAnnotations(config *toml.Tree, path []string) ([]string, error) {
	if config == nil || !config.HasPath(path) {
		return nil, nil
	}
	switch annotationsI := config.GetPath(path).(type) {
	case []string:
		out := make([]string, len(annotationsI))
		copy(out, annotationsI)
		return out, nil
	case []interface{}:
		var annotations []string
		for _, annotation := range annotationsI {
			a, ok := annotation.(string)
			if !ok {
				return nil, fmt.Errorf("invalid annotation: %v", annotation)
			}
			annotations = append(annotations, a)
		}
		return annotations, nil
	default:
		return nil, fmt.Errorf("invalid annotations: %v", annotationsI)
	}
}

// Set sets the specified containerd option.
func (c *Config) Set(key string, value interface{}) {
	config := *c.Tree
	config.SetPath([]string{"plugins", c.CRIRuntimePluginName, key}, value)
	*c.Tree = config
}

// DefaultRuntime returns the default runtime for the cri-o config
func (c Config) DefaultRuntime() string {
	if runtime, ok := c.GetPath([]string{"plugins", c.CRIRuntimePluginName, "containerd", "default_runtime_name"}).(string); ok {
		return runtime
	}
	return ""
}

// EnableCDI sets the enable_cdi field in the Containerd config to true.
func (c *Config) EnableCDI() {
	if c == nil || c.Tree == nil {
		return
	}
	config := *c.Tree
	config.SetPath([]string{"plugins", c.CRIRuntimePluginName, "enable_cdi"}, true)
	*c.Tree = config
}

// RemoveRuntime removes a runtime from the docker config
func (c *Config) RemoveRuntime(name string) error {
	if c == nil || c.Tree == nil {
		return nil
	}

	config := *c.Tree
	c.removeRuntimeFromPlugin(&config, c.CRIRuntimePluginName, name)

	if len(config.Keys()) == 1 && config.Keys()[0] == "version" {
		config.Delete("version")
	}

	*c.Tree = config
	return nil
}

func (c *Config) removeRuntimeFromPlugin(config *toml.Tree, pluginName string, name string) {
	config.DeletePath([]string{"plugins", pluginName, "containerd", "runtimes", name})
	if runtime, ok := config.GetPath([]string{"plugins", pluginName, "containerd", "default_runtime_name"}).(string); ok {
		if runtime == name {
			config.DeletePath([]string{"plugins", pluginName, "containerd", "default_runtime_name"})
		}
	}

	runtimePath := []string{"plugins", pluginName, "containerd", "runtimes", name}
	for i := 0; i < len(runtimePath); i++ {
		if runtimes, ok := config.GetPath(runtimePath[:len(runtimePath)-i]).(*toml.Tree); ok {
			if len(runtimes.Keys()) == 0 {
				config.DeletePath(runtimePath[:len(runtimePath)-i])
			}
		}
	}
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
