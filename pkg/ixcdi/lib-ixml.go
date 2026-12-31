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
	"log"
	"strconv"
	"strings"

	"gitee.com/deep-spark/go-ixml/pkg/ixml"
	"gitee.com/deep-spark/ix-container-runtime/internal/discover"
	"gitee.com/deep-spark/ix-container-runtime/internal/edits"
	"tags.cncf.io/container-device-interface/pkg/cdi"
	"tags.cncf.io/container-device-interface/specs-go"
)

type ixmllib ixcdilib

var _ deviceSpecGeneratorFactory = (*ixmllib)(nil)

func (l *ixmllib) DeviceSpecGenerators(ids ...string) (DeviceSpecGenerator, error) {
	return &ixmlDeviceSpecGenerator{l: l, ids: ids}, nil
}

type ixmlDeviceSpecGenerator struct {
	l   *ixmllib
	ids []string
}

func (g *ixmlDeviceSpecGenerator) GetDeviceSpecs() ([]specs.Device, error) {
	if len(g.ids) == 0 {
		g.ids = []string{"all"}
	}
	return g.l.GetDeviceSpecsByID(g.ids...)
}

func (l *ixmllib) GetCommonEdits() (*cdi.ContainerEdits, error) {
	common, err := l.newCommonDiscoverer()
	if err != nil {
		return nil, fmt.Errorf("failed to create discoverer for common entities: %v", err)
	}
	return edits.FromDiscoverer(common)
}

func (l *ixmllib) newCommonDiscoverer() (discover.Discover, error) {
	control := discover.NewCharDeviceDiscovererWithLogger(l.logger, l.devRoot, []string{"/dev/itrctl"})
	driver, err := (*ixcdilib)(l).newDriverDiscoverer()
	if err != nil {
		return nil, err
	}
	return discover.Merge(control, driver), nil
}

// GetAllDeviceSpecs returns the device specs for all available devices.
func (l *ixmllib) GetAllDeviceSpecs() ([]specs.Device, error) {
	return l.GetDeviceSpecsByID("all")
}

// GetDeviceSpecsByID returns the CDI device specs for devices with the specified IDs.
func (l *ixmllib) GetDeviceSpecsByID(ids ...string) ([]specs.Device, error) {
	if len(ids) == 0 {
		ids = []string{"all"}
	}
	for _, id := range ids {
		if id == "none" {
			return noneDeviceSpecs(), nil
		}
	}

	if err := l.initIXML(); err != nil {
		return nil, err
	}
	defer l.shutdownIXML()

	for _, id := range ids {
		if id == "all" {
			return l.getGPUDeviceSpecs()
		}
	}

	seenIndex := make(map[int]bool)
	var deviceSpecs []specs.Device
	for _, id := range ids {
		device, index, err := l.resolveDevice(id)
		if err != nil {
			return nil, err
		}
		if seenIndex[index] {
			continue
		}
		seenIndex[index] = true
		specsForDevice, err := l.getSpecsForDevice(index, device)
		if err != nil {
			return nil, fmt.Errorf("failed to generate CDI edits for GPU %s: %v", id, err)
		}
		deviceSpecs = append(deviceSpecs, specsForDevice...)
	}
	if len(deviceSpecs) == 0 {
		return nil, fmt.Errorf("no CDI devices matched ids %v", ids)
	}
	return deviceSpecs, nil
}

func noneDeviceSpecs() []specs.Device {
	// CDI does not allow a device with empty containerEdits.
	return []specs.Device{{
		Name: "none",
		ContainerEdits: specs.ContainerEdits{
			Env: []string{"IXCT_EMPTY_DEVICE="},
		},
	}}
}

func (l *ixmllib) initIXML() error {
	var ret ixml.Return
	if l.libraryPath != "" {
		ret = ixml.AbsInit(l.libraryPath)
	} else {
		ret = ixml.Init()
	}
	if ret != ixml.SUCCESS {
		return fmt.Errorf("failed to initialize ixml: %v", ret)
	}
	return nil
}

func (l *ixmllib) shutdownIXML() {
	if ret := ixml.Shutdown(); ret != ixml.SUCCESS {
		log.Printf("failed to shutdown ixml: %v", ret)
	}
}

func (l *ixmllib) resolveDevice(id string) (ixml.Device, int, error) {
	if index, ok := parseDeviceIndex(id); ok {
		var device ixml.Device
		ret := ixml.DeviceGetHandleByIndex(uint(index), &device)
		if ret != ixml.SUCCESS {
			return ixml.Device{}, 0, fmt.Errorf("failed to get device handle from index %s: %v", id, ret)
		}
		return device, index, nil
	}

	device, ret := ixml.GetHandleByUUID(id)
	if ret != ixml.SUCCESS {
		return ixml.Device{}, 0, fmt.Errorf("failed to get device handle from UUID %s: %v", id, ret)
	}
	index, ret := device.GetIndex()
	if ret != ixml.SUCCESS {
		return ixml.Device{}, 0, fmt.Errorf("failed to get device index for %s: %v", id, ret)
	}
	return device, index, nil
}

func parseDeviceIndex(id string) (int, bool) {
	if index, err := strconv.Atoi(id); err == nil && index >= 0 {
		return index, true
	}
	if strings.HasPrefix(id, "gpu") {
		if index, err := strconv.Atoi(strings.TrimPrefix(id, "gpu")); err == nil && index >= 0 {
			return index, true
		}
	}
	return 0, false
}

func (l *ixmllib) getGPUDeviceSpecs() ([]specs.Device, error) {
	count, ret := ixml.DeviceGetCount()
	if ret != ixml.SUCCESS {
		return nil, fmt.Errorf("failed to get count:%v", ret)
	}

	l.logger.Infof("Find GPU device count: %d", count)

	var deviceSpecs []specs.Device
	for i := uint(0); i < count; i++ {
		var device ixml.Device
		ret = ixml.DeviceGetHandleByIndex(i, &device)
		if ret != ixml.SUCCESS {
			return nil, fmt.Errorf("unable to get device at index %d: %v", i, ret)
		}
		specsForDevice, err := l.getSpecsForDevice(int(i), device)
		if err != nil {
			return nil, fmt.Errorf("failed to generate CDI edits for GPU devices: %v", err)
		}
		deviceSpecs = append(deviceSpecs, specsForDevice...)
	}
	return deviceSpecs, nil
}

func (l *ixmllib) getSpecsForDevice(i int, d ixml.Device) ([]specs.Device, error) {
	editsForDevice, err := l.getGPUDeviceEdits(d)
	if err != nil {
		return nil, fmt.Errorf("failed to get edits for device: %v", err)
	}

	uuid, ret := d.GetUUID()
	if ret != ixml.SUCCESS {
		return nil, fmt.Errorf("failed to get uuid for device: %v", ret)
	}
	names, err := l.deviceNamers.GetDeviceNames(i, uuid)
	if err != nil {
		return nil, fmt.Errorf("failed to get device name: %v", err)
	}
	var deviceSpecs []specs.Device
	for _, name := range names {
		spec := specs.Device{
			Name:           name,
			ContainerEdits: *editsForDevice.ContainerEdits,
		}
		deviceSpecs = append(deviceSpecs, spec)
	}
	return deviceSpecs, nil
}

func (l *ixmllib) getGPUDeviceEdits(d ixml.Device) (*cdi.ContainerEdits, error) {
	device, err := l.newFullGPUDiscoverer(d)
	if err != nil {
		return nil, fmt.Errorf("failed to create device discoverer: %v", err)
	}
	editsForDevice, err := edits.FromDiscoverer(device)
	if err != nil {
		return nil, fmt.Errorf("failed to create container edits for device: %v", err)
	}
	return editsForDevice, nil
}

func (l *ixmllib) newFullGPUDiscoverer(d ixml.Device) (discover.Discover, error) {
	requiredInfo := toRequiredInfo{d}
	path, err := requiredInfo.getDevNodePath()
	if err != nil {
		return nil, fmt.Errorf("error getting device node path: %w", err)
	}
	return discover.NewCharDeviceDiscovererWithLogger(l.logger, l.devRoot, []string{path}), nil
}
