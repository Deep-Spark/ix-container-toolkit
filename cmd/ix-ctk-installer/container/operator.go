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

package container

import "path/filepath"

const (
	defaultRuntimeName   = "iluvatar"
	defaultRuntimeBinary = "ix-container-runtime"
	cdiRuntimeName       = "iluvatar-cdi"
	legacyRuntimeName    = "iluvatar-legacy"
	cdiRuntimeBinary     = "ix-container-runtime.cdi"
	legacyRuntimeBinary  = "ix-container-runtime.legacy"
)

// Runtime is a named container engine runtime class to configure.
type Runtime struct {
	Name         string
	Path         string
	SetAsDefault bool
}

// Runtimes is the set of Iluvatar runtimes to install into the engine config.
type Runtimes map[string]Runtime

type runtimeSetConfig struct {
	root                string
	iluvatarRuntimeName string
	setAsDefault        bool
}

// RuntimeSetOption configures GetRuntimes.
type RuntimeSetOption func(*runtimeSetConfig)

// WithRoot sets the directory that contains the toolkit binaries.
func WithRoot(root string) RuntimeSetOption {
	return func(c *runtimeSetConfig) {
		c.root = root
	}
}

// WithIluvatarRuntimeName sets the engine runtime class name for the default Iluvatar runtime.
func WithIluvatarRuntimeName(name string) RuntimeSetOption {
	return func(c *runtimeSetConfig) {
		c.iluvatarRuntimeName = name
	}
}

// WithSetAsDefault marks the default Iluvatar runtime as the engine default.
func WithSetAsDefault(set bool) RuntimeSetOption {
	return func(c *runtimeSetConfig) {
		c.setAsDefault = set
	}
}

// GetRuntimes returns iluvatar, iluvatar-cdi, and iluvatar-legacy runtimes.
func GetRuntimes(opts ...RuntimeSetOption) Runtimes {
	c := &runtimeSetConfig{}
	for _, opt := range opts {
		opt(c)
	}
	if c.iluvatarRuntimeName == "" {
		c.iluvatarRuntimeName = defaultRuntimeName
	}

	runtimes := make(Runtimes)
	runtimes.add(Runtime{
		Name:         c.iluvatarRuntimeName,
		Path:         filepath.Join(c.root, defaultRuntimeBinary),
		SetAsDefault: c.setAsDefault,
	})
	runtimes.add(Runtime{
		Name: cdiRuntimeName,
		Path: filepath.Join(c.root, cdiRuntimeBinary),
	})
	runtimes.add(Runtime{
		Name: legacyRuntimeName,
		Path: filepath.Join(c.root, legacyRuntimeBinary),
	})
	return runtimes
}

func (r Runtimes) add(runtime Runtime) {
	r[runtime.Name] = runtime
}
