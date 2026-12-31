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

package ixdevices

import "gitee.com/deep-spark/ix-container-runtime/internal/logger"

// Option is a function that sets an option on the Interface struct.
type Option func(*Interface)

// WithLogger sets the logger for the Interface struct.
func WithLogger(log logger.Interface) Option {
	return func(i *Interface) {
		i.logger = log
	}
}

// WithDevRoot sets the root directory for Iluvatar device nodes.
func WithDevRoot(devRoot string) Option {
	return func(i *Interface) {
		i.devRoot = devRoot
	}
}

// WithDevicesPath overrides /proc/devices (tests).
func WithDevicesPath(path string) Option {
	return func(i *Interface) {
		i.devicesPath = path
	}
}

// WithMknoder overrides mknod (tests).
func WithMknoder(m mknoder) Option {
	return func(i *Interface) {
		i.mknoder = m
	}
}
