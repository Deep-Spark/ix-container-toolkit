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
	"gitee.com/deep-spark/ix-container-runtime/internal/logger"
)

type ixcdilib struct {
	logger                       logger.Interface
	libraryPath                  string
	driverRoot                   string
	devRoot                      string
	deviceNamers                 DeviceNamers
	vendor                       string
	class                        string
	supportedDriverCapabilities  string
	hookCreator                  discover.HookCreator
}

// New creates a new ixcdi library
func New(opts ...Option) (Interface, error) {
	o := populateOptions(opts...)

	l := &ixcdilib{
		logger:                      mustLogger(o.logger),
		libraryPath:                 o.libraryPath,
		driverRoot:                  o.driverRoot,
		devRoot:                     o.devRoot,
		deviceNamers:                o.deviceNamers,
		vendor:                      o.vendor,
		class:                       o.class,
		supportedDriverCapabilities: o.supportedDriverCapabilities,
		hookCreator: discover.NewHookCreator(
			discover.WithIxCDIHookPath(o.ixCDIHookPath),
			discover.WithLdconfigPath(o.ldconfigPath),
			discover.WithDisabledHooks(o.disabledHooks...),
			discover.WithEnabledHooks(o.enabledHooks...),
		),
	}

	var factory deviceSpecGeneratorFactory
	switch o.mode {
	case ModeManagement:
		factory = (*managementlib)(l)
	case ModeIxml:
		factory = (*ixmllib)(l)
	default:
		return nil, fmt.Errorf("unknown mode %q", o.mode)
	}

	return &wrapper{
		factory:             factory,
		vendor:              l.vendor,
		class:               l.class,
		mergedDeviceOptions: o.mergedDeviceOptions,
	}, nil
}
