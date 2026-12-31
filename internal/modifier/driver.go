/**
# Copyright (c) 2026, Shanghai Iluvatar CoreX Semiconductor Co., Ltd.
# All Rights Reserved.
#
# Licensed under the Apache License, Version 2.0 (the "License"); you may
# not use this file except in compliance with the License. You may obtain
# a copy of the License at
#
# http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.
**/

package modifier

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"gitee.com/deep-spark/ix-container-runtime/internal/config"
	"gitee.com/deep-spark/ix-container-runtime/internal/config/image"
	"gitee.com/deep-spark/ix-container-runtime/internal/discover"
	"gitee.com/deep-spark/ix-container-runtime/internal/logger"
	"gitee.com/deep-spark/ix-container-runtime/internal/oci"
)

const (
	containerBinDir      = "/usr/bin"
	containerLibDirAMD64 = "/usr/lib/x86_64-linux-gnu"
	containerLibDirARM64 = "/usr/lib/aarch64-linux-gnu"
	containerLibDir64    = "/usr/lib64"
	defaultIxCDIHookPath = "/usr/local/bin/ix-cdi-hook"
	defaultLdconfigPath  = "/sbin/ldconfig"
)

// NewDriverMountModifier injects host Driver UMD files for IX_DRIVER_CAPABILITIES
// (default utility,compute,imex).
// rootfs is the absolute path to the container root filesystem (used for debian_version detection).
func NewDriverMountModifier(log logger.Interface, img image.CUDA, cfg *config.Config, rootfs string, host hostIXMLInfo) (oci.SpecModifier, error) {
	_ = host
	if !img.WantsDriverMounts() {
		return nil, nil
	}

	caps, err := img.RequestedDriverCapabilities()
	if err != nil {
		return nil, err
	}
	utility := caps.Has(image.DriverCapabilityUtility)
	compute := caps.Has(image.DriverCapabilityCompute)
	imex := caps.Has(image.DriverCapabilityImex)
	if !utility && !compute && !imex {
		return nil, nil
	}

	var libraries []string
	var binaries []string
	if utility {
		libraries = append(libraries, "libixml.so*")
		binaries = append(binaries, "ixsmi")
	}
	if compute {
		libraries = append(libraries, "libcuda.so*")
	}
	if imex {
		libraries = append(libraries, image.ImexLibraryGlobs...)
	}

	ldconfigPath := defaultLdconfigPath
	if cfg != nil {
		if p := cfg.NormalizeLDConfigPath(); p != "" {
			ldconfigPath = p
		}
	}

	d, err := discover.NewDriverFiles(discover.DriverFiles{
		Logger:          log,
		DriverRoot:      cfg.GetDriverRoot(),
		HookCreator:     discover.NewHookCreator(discover.WithIxCDIHookPath(resolveIxCDIHookPath()), discover.WithLdconfigPath(ldconfigPath)),
		Libraries:       libraries,
		Binaries:        binaries,
		ContainerLibDir: resolveContainerLibsDir(rootfs),
		ContainerBinDir: containerBinDir,
	})
	if err != nil {
		return nil, err
	}

	return newModifierFromDiscoverer(log, d), nil
}

// resolveContainerLibsDir chooses the container library destination path.
// Debian/Ubuntu images (presence of /etc/debian_version) use multiarch paths;
// otherwise /usr/lib64 is used
func resolveContainerLibsDir(rootfs string) string {
	if rootfs != "" {
		if _, err := os.Stat(filepath.Join(rootfs, "etc", "debian_version")); err == nil {
			switch runtime.GOARCH {
			case "amd64":
				return containerLibDirAMD64
			case "arm64":
				return containerLibDirARM64
			}
		}
	}
	return containerLibDir64
}

func resolveIxCDIHookPath() string {
	if p, err := exec.LookPath("ix-cdi-hook"); err == nil {
		return p
	}
	return defaultIxCDIHookPath
}
