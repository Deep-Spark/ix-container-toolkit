/**
# Copyright (c) 2026, Shanghai Iluvatar CoreX Semiconductor Co., Ltd.
# All Rights Reserved.
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
# http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.
**/

package image

import (
	"fmt"
	"sort"
	"strings"
)

const (
	DriverCapabilityAll     = "all"
	DriverCapabilityUtility = "utility"
	DriverCapabilityCompute = "compute"
	DriverCapabilityImex    = "imex"

	// DefaultDriverCapabilities is used when IX_DRIVER_CAPABILITIES or
	// supported-driver-capabilities is unset.
	DefaultDriverCapabilities = "utility,compute,imex"

	EnvVarIXDriverCapabilities = "IX_DRIVER_CAPABILITIES"
)

// ImexLibraryGlobs are host driver libraries mounted for the imex capability.
var ImexLibraryGlobs = []string{
	"libbmemlink_driver.so*",
	"libimex_api.so*",
	"libimex_client.so*",
	"libimexd_runtime.so*",
}

// DriverCapabilities is the set of requested driver capabilities.
type DriverCapabilities map[string]bool

func NewDriverCapabilities(commaSeparated string) DriverCapabilities {
	caps := make(DriverCapabilities)
	for _, part := range strings.Split(commaSeparated, ",") {
		part = strings.TrimSpace(strings.ToLower(part))
		if part != "" {
			caps[part] = true
		}
	}
	return caps
}

func (c DriverCapabilities) Has(id string) bool {
	return c.IsAll() || c[strings.ToLower(id)]
}

// IsAll indicates whether the set of capabilities is `all`.
func (c DriverCapabilities) IsAll() bool {
	return c[DriverCapabilityAll]
}

// List returns a sorted list of capability names.
func (c DriverCapabilities) List() []string {
	var capabilities []string
	for capability := range c {
		capabilities = append(capabilities, capability)
	}
	sort.Strings(capabilities)
	return capabilities
}

// String returns the string representation of the driver capabilities.
func (c DriverCapabilities) String() string {
	if c.IsAll() {
		return DriverCapabilityAll
	}
	return strings.Join(c.List(), ",")
}

// Intersection returns capabilities present in both c and s2.
func (c DriverCapabilities) Intersection(s2 DriverCapabilities) DriverCapabilities {
	if s2.IsAll() {
		return c
	}
	if c.IsAll() {
		return s2
	}

	intersection := make(DriverCapabilities)
	for capability := range s2 {
		if c[capability] {
			intersection[capability] = true
		}
	}
	return intersection
}

func (i CUDA) supportedDriverCapabilities() DriverCapabilities {
	if i.Cfg == nil || strings.TrimSpace(i.Cfg.SupportedDriverCapabilities) == "" {
		return NewDriverCapabilities(DefaultDriverCapabilities)
	}
	return NewDriverCapabilities(i.Cfg.SupportedDriverCapabilities)
}

func (i CUDA) RequestedDriverCapabilities() (DriverCapabilities, error) {
	supported := i.supportedDriverCapabilities()
	capabilities := supported.Intersection(NewDriverCapabilities(DefaultDriverCapabilities))

	if !i.HasEnvvar(EnvVarIXDriverCapabilities) {
		return capabilities, nil
	}

	capsEnv := strings.TrimSpace(i.Getenv(EnvVarIXDriverCapabilities))
	if capsEnv == "" {
		return capabilities, nil
	}

	envCapabilities := NewDriverCapabilities(capsEnv)
	capabilities = supported.Intersection(envCapabilities)
	if !envCapabilities.IsAll() && len(capabilities) != len(envCapabilities) {
		return DriverCapabilities{}, fmt.Errorf("unsupported capabilities found in env %s '%v' (allowed '%v')", EnvVarIXDriverCapabilities, envCapabilities, supported)
	}
	return capabilities, nil
}

// WantsDriverMounts is true when VisibleDevices reports at least one request
// (including "none").
func (i CUDA) WantsDriverMounts() bool {
	return len(i.VisibleDevices()) > 0
}
