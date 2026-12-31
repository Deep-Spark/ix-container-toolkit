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
	"tags.cncf.io/container-device-interface/pkg/cdi"
	"tags.cncf.io/container-device-interface/specs-go"

	"gitee.com/deep-spark/ix-container-runtime/internal/discover"
	"gitee.com/deep-spark/ix-container-runtime/pkg/ixcdi/spec"
)

// Interface defines the API for the ixcdi package
type Interface interface {
	SpecGenerator
	GetCommonEdits() (*cdi.ContainerEdits, error)
	GetDeviceSpecsByID(...string) ([]specs.Device, error)
	GetAllDeviceSpecs() ([]specs.Device, error)
}

// A SpecGenerator is used to generate a complete CDI spec for a collected set of devices.
type SpecGenerator interface {
	GetSpec(...string) (spec.Interface, error)
}

// A DeviceSpecGenerator is used to generate the specs for one or more devices.
type DeviceSpecGenerator interface {
	GetDeviceSpecs() ([]specs.Device, error)
}

// A HookName represents one of the predefined Iluvatar CDI hooks.
type HookName = discover.HookName

const (
	AllHooks             = discover.AllHooks
	CreateSymlinksHook   = discover.CreateSymlinksHook
	EnableCudaCompatHook = discover.EnableCudaCompatHook
	UpdateLDCacheHook    = discover.UpdateLDCacheHook
)
