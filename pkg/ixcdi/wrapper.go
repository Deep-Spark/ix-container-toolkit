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

	"tags.cncf.io/container-device-interface/pkg/cdi"
	"tags.cncf.io/container-device-interface/specs-go"

	"gitee.com/deep-spark/ix-container-runtime/pkg/ixcdi/spec"
	"gitee.com/deep-spark/ix-container-runtime/pkg/ixcdi/transform"
)

const envVarIXVisibleDevices = "IX_VISIBLE_DEVICES"

type deviceSpecGeneratorFactory interface {
	DeviceSpecGenerators(...string) (DeviceSpecGenerator, error)
	GetCommonEdits() (*cdi.ContainerEdits, error)
}

type wrapper struct {
	factory deviceSpecGeneratorFactory

	vendor              string
	class               string
	mergedDeviceOptions []transform.MergedDeviceOption
}

var _ Interface = (*wrapper)(nil)

func (l *wrapper) GetSpec(devices ...string) (spec.Interface, error) {
	if len(devices) == 0 {
		devices = append(devices, "all")
	}
	deviceSpecs, err := l.GetDeviceSpecsByID(devices...)
	if err != nil {
		return nil, err
	}

	edits, err := l.GetCommonEdits()
	if err != nil {
		return nil, err
	}

	opts := []spec.Option{
		spec.WithDeviceSpecs(deviceSpecs),
		spec.WithEdits(*edits.ContainerEdits),
		spec.WithVendor(l.vendor),
		spec.WithClass(l.class),
	}
	if len(l.mergedDeviceOptions) > 0 {
		opts = append(opts, spec.WithMergedDeviceOptions(l.mergedDeviceOptions...))
	}
	return spec.New(opts...)
}

func (l *wrapper) GetDeviceSpecsByID(devices ...string) ([]specs.Device, error) {
	generators, err := l.factory.DeviceSpecGenerators(devices...)
	if err != nil {
		return nil, fmt.Errorf("failed to construct device spec generators: %w", err)
	}
	return generators.GetDeviceSpecs()
}

func (l *wrapper) GetAllDeviceSpecs() ([]specs.Device, error) {
	return l.GetDeviceSpecsByID("all")
}

func (l *wrapper) GetCommonEdits() (*cdi.ContainerEdits, error) {
	edits, err := l.factory.GetCommonEdits()
	if err != nil {
		return nil, err
	}
	edits.Env = append(edits.Env, envVarIXVisibleDevices+"=void")
	return edits, nil
}

// DeviceSpecGenerators can be used to combine multiple device spec generators.
type DeviceSpecGenerators []DeviceSpecGenerator

var _ DeviceSpecGenerator = (DeviceSpecGenerators)(nil)

func (g DeviceSpecGenerators) GetDeviceSpecs() ([]specs.Device, error) {
	var allDeviceSpecs []specs.Device
	for _, dsg := range g {
		if dsg == nil {
			continue
		}
		deviceSpecs, err := dsg.GetDeviceSpecs()
		if err != nil {
			return nil, err
		}
		allDeviceSpecs = append(allDeviceSpecs, deviceSpecs...)
	}
	return allDeviceSpecs, nil
}
