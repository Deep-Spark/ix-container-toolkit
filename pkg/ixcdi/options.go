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

package ixcdi

import (
	"gitee.com/deep-spark/ix-container-runtime/internal/logger"
	"gitee.com/deep-spark/ix-container-runtime/internal/discover"
	"gitee.com/deep-spark/ix-container-runtime/pkg/ixcdi/transform"
)

type options struct {
	logger                      logger.Interface
	mode                        Mode
	deviceNamers                DeviceNamers
	driverRoot                  string
	devRoot                     string
	libraryPath                 string
	ixCDIHookPath               string
	ldconfigPath                string
	vendor                      string
	class                       string
	supportedDriverCapabilities string
	disabledHooks               []discover.HookName
	enabledHooks                []discover.HookName
	mergedDeviceOptions         []transform.MergedDeviceOption
}

func populateOptions(opts ...Option) *options {
	o := &options{
		mode:          ModeIxml,
		driverRoot:    defaultDriverRoot,
		ixCDIHookPath: "/usr/local/bin/ix-cdi-hook",
	}
	for _, opt := range opts {
		opt(o)
	}
	if o.logger == nil {
		o.logger = logger.New()
	}
	if len(o.deviceNamers) == 0 {
		indexNamer, _ := NewDeviceNamer(DeviceNameStrategyIndex)
		o.deviceNamers = []DeviceNamer{indexNamer}
	}
	if o.devRoot == "" {
		o.devRoot = "/"
	}
	if o.vendor == "" {
		o.vendor = "iluvatar.com"
	}
	if o.class == "" {
		o.class = "gpu"
	}
	return o
}

// Option is a function that configures the ixcdilib
type Option func(*options)

// WithMode sets the discovery mode for CDI spec generation.
func WithMode[m modeConstraint](mode m) Option {
	return func(o *options) {
		o.mode = Mode(mode)
	}
}

func WithLogger(log logger.Interface) Option {
	return func(o *options) {
		o.logger = log
	}
}

func WithDeviceNamers(namers ...DeviceNamer) Option {
	return func(l *options) {
		l.deviceNamers = namers
	}
}

func WithVendor(vendor string) Option {
	return func(o *options) {
		o.vendor = vendor
	}
}

func WithClass(class string) Option {
	return func(o *options) {
		o.class = class
	}
}

func WithLibraryPath(path string) Option {
	return func(o *options) {
		o.libraryPath = path
	}
}

func WithDriverRoot(root string) Option {
	return func(o *options) {
		if root != "" {
			o.driverRoot = root
		}
	}
}

func WithDevRoot(root string) Option {
	return func(o *options) {
		o.devRoot = root
	}
}

func WithIxCDIHookPath(path string) Option {
	return func(o *options) {
		if path != "" {
			o.ixCDIHookPath = path
		}
	}
}

func WithLdconfigPath(path string) Option {
	return func(o *options) {
		o.ldconfigPath = path
	}
}

// WithSupportedDriverCapabilities sets the allow-list from config.toml
// supported-driver-capabilities (e.g. enabling imex library mounts).
func WithSupportedDriverCapabilities(caps string) Option {
	return func(o *options) {
		o.supportedDriverCapabilities = caps
	}
}

func WithDisabledHooks(hooks ...string) Option {
	return func(o *options) {
		for _, h := range hooks {
			o.disabledHooks = append(o.disabledHooks, discover.HookName(h))
		}
	}
}

func WithEnabledHooks(hooks ...string) Option {
	return func(o *options) {
		for _, h := range hooks {
			o.enabledHooks = append(o.enabledHooks, discover.HookName(h))
		}
	}
}

func WithMergedDeviceOptions(opts ...transform.MergedDeviceOption) Option {
	return func(o *options) {
		o.mergedDeviceOptions = opts
	}
}
