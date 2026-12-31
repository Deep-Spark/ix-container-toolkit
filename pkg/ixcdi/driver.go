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
	"gitee.com/deep-spark/ix-container-runtime/internal/config/image"
	"gitee.com/deep-spark/ix-container-runtime/internal/discover"
	"gitee.com/deep-spark/ix-container-runtime/internal/logger"
)

const (
	defaultDriverRoot = "/usr/local/corex"
)

// newDriverDiscoverer locates driver libraries and management binaries under the driver root.
// Mount Paths stay relative to the driver root (no debian /usr/bin remapping).
func (l *ixcdilib) newDriverDiscoverer() (discover.Discover, error) {
	root := l.driverRoot
	if root == "" {
		root = defaultDriverRoot
	}
	libraries := []string{"libixml.so*", "libcuda.so*"}
	if image.NewDriverCapabilities(l.supportedDriverCapabilities).Has(image.DriverCapabilityImex) {
		libraries = append(libraries, image.ImexLibraryGlobs...)
	}
	return discover.NewDriverFiles(discover.DriverFiles{
		Logger:      l.logger,
		DriverRoot:  root,
		HookCreator: l.hookCreator,
		Libraries:   libraries,
		Binaries:    []string{"ixsmi"},
	})
}

func mustLogger(log logger.Interface) logger.Interface {
	if log == nil {
		return &logger.NullLogger{}
	}
	return log
}
