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
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/pelletier/go-toml"
)

func dropInDir(configPath string) string {
	return filepath.Join(filepath.Dir(configPath), filepath.Base(configPath)+".d")
}

func listDropInConfigs(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var files []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasSuffix(name, ".conf") || strings.HasSuffix(name, ".toml") {
			files = append(files, filepath.Join(dir, name))
		}
	}
	sort.Strings(files)
	return files, nil
}

func mergeTrees(into, from *toml.Tree) error {
	if into == nil || from == nil {
		return nil
	}

	for _, key := range from.Keys() {
		value := from.Get(key)
		subtree, ok := value.(*toml.Tree)
		if !ok {
			into.Set(key, value)
			continue
		}

		existing := into.Get(key)
		if existingSub, ok := existing.(*toml.Tree); ok {
			if err := mergeTrees(existingSub, subtree); err != nil {
				return err
			}
			continue
		}

		copied, err := toml.Load(subtree.String())
		if err != nil {
			into.Set(key, subtree)
			continue
		}
		into.Set(key, copied)
	}

	return nil
}

// loadMergedConfig loads crio.conf (if present) and merges all drop-in files
// from crio.conf.d in lexical order, matching CRI-O 1.28+ package layout.
func (b *builder) loadMergedConfig(configPath string) (*Config, error) {
	merged, err := toml.Load("")
	if err != nil {
		return nil, err
	}

	if info, err := os.Stat(configPath); err == nil {
		if info.IsDir() {
			return nil, fmt.Errorf("config file is a directory")
		}
		b.logInfof("Loading config from %v", configPath)
		tree, err := toml.LoadFile(configPath)
		if err != nil {
			return nil, err
		}
		if err := mergeTrees(merged, tree); err != nil {
			return nil, err
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	} else {
		b.logInfof("Config file %v does not exist", configPath)
	}

	dropIns, err := listDropInConfigs(dropInDir(configPath))
	if err != nil {
		return nil, err
	}
	for _, dropIn := range dropIns {
		b.logInfof("Loading config from %v", dropIn)
		tree, err := toml.LoadFile(dropIn)
		if err != nil {
			return nil, fmt.Errorf("failed to load %v: %w", dropIn, err)
		}
		if err := mergeTrees(merged, tree); err != nil {
			return nil, err
		}
	}

	return &Config{Tree: merged}, nil
}

func (b *builder) logInfof(format string, args ...interface{}) {
	if b.logger != nil {
		b.logger.Infof(format, args...)
	}
}
