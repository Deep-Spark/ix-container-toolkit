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
	"gitee.com/deep-spark/ix-container-runtime/internal/logger"
	"gitee.com/deep-spark/ix-container-runtime/pkg/lookup"
)

// charDevices is a discover for a list of character devices
type charDevices mounts

var _ Discover = (*charDevices)(nil)

// NewCharDeviceDiscoverer creates a discoverer which locates the specified set of device nodes.
func NewCharDeviceDiscoverer(devices []string) Discover {
	return NewCharDeviceDiscovererWithLogger(&logger.NullLogger{}, "/", devices)
}

// NewCharDeviceDiscovererWithLogger creates a char-device discoverer with an explicit logger and root.
func NewCharDeviceDiscovererWithLogger(log logger.Interface, devRoot string, devices []string) Discover {
	if log == nil {
		log = &logger.NullLogger{}
	}
	if devRoot == "" {
		devRoot = "/"
	}
	locator := lookup.NewCharDeviceLocator(
		lookup.WithLogger(log),
		lookup.WithRoot(devRoot),
	)
	return (*charDevices)(newMounts(log, locator, devRoot, devices))
}

// Mounts returns nil; character devices are not mounts.
func (d *charDevices) Mounts() ([]Mount, error) {
	return nil, nil
}

// Devices returns the discovered devices for the charDevices.
func (d *charDevices) Devices() ([]Device, error) {
	devicesAsMounts, err := (*mounts)(d).Mounts()
	if err != nil {
		return nil, err
	}
	var devices []Device
	for _, mount := range devicesAsMounts {
		devices = append(devices, Device{
			HostPath: mount.HostPath,
			Path:     mount.Path,
		})
	}
	return devices, nil
}
