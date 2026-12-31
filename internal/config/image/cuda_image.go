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

package image

import (
	"path/filepath"
	"sort"
	"strings"

	"gitee.com/deep-spark/ix-container-runtime/internal/config"
	"github.com/opencontainers/runtime-spec/specs-go"
)

const (
	EnvVarIXVisibleDevices = "IX_VISIBLE_DEVICES"

	DeviceListAsVolumeMountsRoot = "/var/run/iluvatar-container-devices"
)

// CUDA represents a CUDA image that can be used for GPU computing. This wraps
// a map of environment variable to values that can be used to perform lookups
// such as requirements.
type CUDA struct {
	env                map[string]string
	mounts             []specs.Mount
	annotations        map[string]string
	annotationPrefixes []string
	Cfg                *config.Config

	isPrivileged                   bool
	acceptDeviceListAsVolumeMounts bool
	acceptEnvvarUnprivileged       bool
}

// NewCUDAImageFromSpec creates a CUDA image from the input OCI runtime spec.
func NewCUDAImageFromSpec(spec *specs.Spec, cfg *config.Config) (CUDA, error) {
	var env []string
	var mounts []specs.Mount
	var annotations map[string]string
	if spec != nil {
		if spec.Process != nil {
			env = spec.Process.Env
		}
		mounts = spec.Mounts
		annotations = spec.Annotations
	}

	var prefixes []string
	acceptMounts := false
	acceptEnvvar := true
	if cfg != nil {
		prefixes = cfg.IXContainerRuntimeConfig.Modes.CDI.AnnotationPrefixes
		acceptMounts = cfg.AcceptDeviceListAsVolumeMounts
		acceptEnvvar = cfg.AcceptEnvvarUnprivileged
	}

	return New(
		WithEnv(env),
		WithMounts(mounts),
		WithAnnotations(annotations),
		WithAnnotationsPrefixes(prefixes),
		WithConfig(cfg),
		WithPrivileged(isPrivileged(spec)),
		WithAcceptDeviceListAsVolumeMounts(acceptMounts),
		WithAcceptEnvvarUnprivileged(acceptEnvvar),
	)
}

func (i CUDA) DevicesFromEnvvars(envVar string) VisibleDevices {
	var devices []string

	val := i.env[envVar]
	for _, d := range strings.Split(val, ",") {
		trimmed := strings.TrimSpace(d)
		if len(trimmed) > 0 {
			devices = append(devices, trimmed)
		}
	}

	return NewVisibleDevices(devices...)
}

// VisibleDevices returns requested devices. Priority is CDI annotations,
// then volume-mount requests (if enabled), then IX_VISIBLE_DEVICES.
func (i CUDA) VisibleDevices() []string {
	if devices := i.cdiDeviceRequestsFromAnnotations(); len(devices) > 0 {
		return devices
	}

	if i.acceptDeviceListAsVolumeMounts {
		if devices := i.visibleDevicesFromMounts(); len(devices) > 0 {
			return devices
		}
	}

	envVarDeviceRequests := i.DevicesFromEnvvars(EnvVarIXVisibleDevices).List()
	if len(envVarDeviceRequests) == 0 {
		return nil
	}

	if i.isPrivileged || i.acceptEnvvarUnprivileged {
		return envVarDeviceRequests
	}

	return nil
}

func (i CUDA) visibleDevicesFromMounts() []string {
	return i.requestsFromMounts()
}

func (i CUDA) requestsFromMounts() []string {
	root := filepath.Clean(DeviceListAsVolumeMountsRoot)
	seen := make(map[string]bool)
	var devices []string
	for _, m := range i.mounts {
		source := filepath.Clean(m.Source)
		if source != "/dev/null" {
			continue
		}

		destination := filepath.Clean(m.Destination)
		if seen[destination] {
			continue
		}
		seen[destination] = true

		if !strings.HasPrefix(destination, root) {
			continue
		}

		device := strings.Trim(strings.TrimPrefix(destination, root), "/")
		if len(device) == 0 {
			continue
		}
		devices = append(devices, device)
	}
	return devices
}

func (i CUDA) cdiDeviceRequestsFromAnnotations() []string {
	if len(i.annotationPrefixes) == 0 || len(i.annotations) == 0 {
		return nil
	}

	var annotationKeys []string
	for key := range i.annotations {
		for _, prefix := range i.annotationPrefixes {
			if strings.HasPrefix(key, prefix) {
				annotationKeys = append(annotationKeys, key)
				break
			}
		}
	}
	sort.Strings(annotationKeys)

	var devices []string
	for _, key := range annotationKeys {
		for _, d := range strings.Split(i.annotations[key], ",") {
			trimmed := strings.TrimSpace(d)
			if trimmed != "" {
				devices = append(devices, trimmed)
			}
		}
	}
	return devices
}

func (i CUDA) Getenv(key string) string {
	return i.env[key]
}

func (i CUDA) HasEnvvar(key string) bool {
	_, exists := i.env[key]
	return exists
}
