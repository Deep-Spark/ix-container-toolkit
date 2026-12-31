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

package discover

import (
	"path/filepath"

	"tags.cncf.io/container-device-interface/pkg/cdi"
)

// A HookName represents a supported CDI hook.
type HookName string

// An OCIHookType is the OCI lifecycle stage at which a CDI hook runs.
type OCIHookType string

const (
	OCIHookTypeCreateContainer = OCIHookType(cdi.CreateContainerHook)

	AllHooks              = HookName("all")
	CreateSymlinksHook    = HookName("create-symlinks")
	EnableCudaCompatHook  = HookName("enable-cuda-compat")
	UpdateLDCacheHook     = HookName("update-ldcache")

	defaultIxCDIHookPath = "/usr/local/bin/ix-cdi-hook"
)

// defaultDisabledHooks are skipped unless explicitly enabled.
var defaultDisabledHooks = []HookName{
	EnableCudaCompatHook,
}

var _ Discover = (*Hook)(nil)

func (h *Hook) Devices() ([]Device, error) { return nil, nil }
func (h *Hook) EnvVars() ([]EnvVar, error) { return nil, nil }
func (h *Hook) Mounts() ([]Mount, error)   { return nil, nil }

func (h *Hook) Hooks() ([]Hook, error) {
	if h == nil {
		return nil, nil
	}
	return []Hook{*h}, nil
}

type hookCreatorOptions struct {
	ixCDIHookPath string
	ldconfigPath  string
	disabledHooks []HookName
	enabledHooks  []HookName
}

type Option func(*hookCreatorOptions)

type cdiHookCreator struct {
	ixCDIHookPath string
	ldconfigPath  string
	disabledHooks map[HookName]bool
	fixedArgs     []string
}

type allDisabledHookCreator struct{}

func (a *allDisabledHookCreator) Create(name HookName, args ...string) *Hook {
	return nil
}

// HookCreator creates discover hooks for CDI specs.
type HookCreator interface {
	Create(HookName, ...string) *Hook
}

func WithDisabledHooks(hooks ...HookName) Option {
	return func(c *hookCreatorOptions) {
		c.disabledHooks = append(c.disabledHooks, hooks...)
	}
}

func WithEnabledHooks(hooks ...HookName) Option {
	return func(c *hookCreatorOptions) {
		c.enabledHooks = append(c.enabledHooks, hooks...)
	}
}

func WithLdconfigPath(ldconfigPath string) Option {
	return func(c *hookCreatorOptions) {
		c.ldconfigPath = ldconfigPath
	}
}

func WithIxCDIHookPath(path string) Option {
	return func(c *hookCreatorOptions) {
		c.ixCDIHookPath = path
	}
}

func NewHookCreator(opts ...Option) HookCreator {
	o := &hookCreatorOptions{
		ixCDIHookPath: defaultIxCDIHookPath,
	}
	for _, opt := range opts {
		opt(o)
	}

	o.disabledHooks = append(o.disabledHooks, defaultDisabledHooks...)

	disabledHooks := make(map[HookName]bool)
	for _, h := range o.disabledHooks {
		disabledHooks[h] = true
	}

	if disabledHooks[AllHooks] && len(o.enabledHooks) == 0 {
		return &allDisabledHookCreator{}
	}

	for _, h := range o.enabledHooks {
		disabledHooks[h] = false
	}

	return &cdiHookCreator{
		ixCDIHookPath: o.ixCDIHookPath,
		ldconfigPath:  o.ldconfigPath,
		disabledHooks: disabledHooks,
		fixedArgs:     getFixedArgsForCDIHookCLI(o.ixCDIHookPath),
	}
}

func (c cdiHookCreator) Create(name HookName, args ...string) *Hook {
	if c.isDisabled(name, args...) {
		return nil
	}
	return &Hook{
		Lifecycle: string(OCIHookTypeCreateContainer),
		Path:      c.ixCDIHookPath,
		Args:      append(c.requiredArgs(name), c.transformArgs(name, args...)...),
	}
}

func (c cdiHookCreator) isDisabled(name HookName, args ...string) bool {
	disabled, ok := c.disabledHooks[name]
	if ok {
		return disabled
	}
	if c.disabledHooks[AllHooks] {
		return true
	}
	if name == CreateSymlinksHook {
		return len(args) == 0
	}
	return false
}

func (c cdiHookCreator) requiredArgs(name HookName) []string {
	return append(c.fixedArgs, string(name))
}

func (c cdiHookCreator) transformArgs(name HookName, args ...string) []string {
	var transformedArgs []string
	switch name {
	case CreateSymlinksHook:
		for _, arg := range args {
			transformedArgs = append(transformedArgs, "--link", arg)
		}
	case UpdateLDCacheHook:
		if c.ldconfigPath != "" {
			transformedArgs = append(transformedArgs, "--ldconfig-path", c.ldconfigPath)
		}
		for _, arg := range args {
			transformedArgs = append(transformedArgs, "--folder", arg)
		}
	default:
		return args
	}
	return transformedArgs
}

func getFixedArgsForCDIHookCLI(ixCDIHookPath string) []string {
	base := filepath.Base(ixCDIHookPath)
	if base == "ix-ctk" {
		return []string{base, "hook"}
	}
	return []string{base}
}
