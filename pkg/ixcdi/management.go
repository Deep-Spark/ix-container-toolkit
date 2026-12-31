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
	"fmt"

	"gitee.com/deep-spark/ix-container-runtime/internal/discover"
	"gitee.com/deep-spark/ix-container-runtime/internal/edits"
	"tags.cncf.io/container-device-interface/pkg/cdi"
	"tags.cncf.io/container-device-interface/specs-go"
)

type managementlib ixcdilib

var _ deviceSpecGeneratorFactory = (*managementlib)(nil)
var _ DeviceSpecGenerator = (*managementlib)(nil)

func (l *managementlib) DeviceSpecGenerators(...string) (DeviceSpecGenerator, error) {
	return l, nil
}

// GetDeviceSpecs returns the CDI device specs for a single all device.
func (l *managementlib) GetDeviceSpecs() ([]specs.Device, error) {
	devices := l.newManagementDeviceDiscoverer()

	editsForDevices, err := edits.FromDiscoverer(devices)
	if err != nil {
		return nil, fmt.Errorf("failed to create edits from discoverer: %v", err)
	}

	if len(editsForDevices.DeviceNodes) == 0 {
		return nil, fmt.Errorf("no Iluvatar device nodes found")
	}

	device := specs.Device{
		Name:           "all",
		ContainerEdits: *editsForDevices.ContainerEdits,
	}
	return []specs.Device{device}, nil
}

// GetCommonEdits returns driver library/tool mounts and hooks for management containers.
func (l *managementlib) GetCommonEdits() (*cdi.ContainerEdits, error) {
	driver, err := (*ixcdilib)(l).newDriverDiscoverer()
	if err != nil {
		return nil, fmt.Errorf("failed to create driver library discoverer: %v", err)
	}
	return edits.FromDiscoverer(driver)
}

// newManagementDeviceDiscoverer returns a discoverer that globs Iluvatar device nodes.
// IXML is not used to enumerate GPUs.
func (l *managementlib) newManagementDeviceDiscoverer() discover.Discover {
	return discover.NewCharDeviceDiscovererWithLogger(
		l.logger,
		l.devRoot,
		[]string{
			"/dev/iluvatar*",
			"/dev/itrctl",
		},
	)
}
