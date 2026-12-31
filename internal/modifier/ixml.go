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

package modifier

import (
	"fmt"
	"strconv"
	"strings"

	"gitee.com/deep-spark/go-ixml/pkg/ixml"
	"gitee.com/deep-spark/ix-container-runtime/internal/config"
	"gitee.com/deep-spark/ix-container-runtime/internal/logger"
	"github.com/opencontainers/runtime-spec/specs-go"
)

// IndexDevice associates an OCI device node with its IXML device index.
type IndexDevice struct {
	specs.LinuxDevice
	Index uint
	UUID  string
}

type hostIXMLInfo struct {
	devices       map[uint]IndexDevice
	driverVersion string
	cudaVersion   string
}

func libraryPathFrom(cfg *config.Config) string {
	if cfg == nil {
		return ""
	}
	return cfg.LibraryPath()
}

// initIXML initializes IXML and returns a cleanup that must be deferred on success.
func initIXML(log logger.Interface, libraryPath string) (cleanup func(), ok bool) {
	var ret ixml.Return
	if libraryPath != "" {
		ret = ixml.AbsInit(libraryPath)
	} else {
		ret = ixml.Init()
	}
	if ret != ixml.SUCCESS {
		log.Debugf("unable to initialize IXML: %v (librarypath=%v)", ret, libraryPath)
		return nil, false
	}
	return func() {
		if ret := ixml.Shutdown(); ret != ixml.SUCCESS {
			log.Debugf("failed to shutdown IXML: %v", ret)
		}
	}, true
}

// queryHostIXML enumerates GPUs and reads host driver / CUDA versions in one IXML session.
func queryHostIXML(log logger.Interface, libraryPath string) hostIXMLInfo {
	cleanup, ok := initIXML(log, libraryPath)
	if !ok {
		return hostIXMLInfo{}
	}
	defer cleanup()

	info := hostIXMLInfo{
		devices: enumerateDevices(log),
	}
	info.driverVersion, info.cudaVersion = readHostVersions(log)
	return info
}

func enumerateDevices(log logger.Interface) map[uint]IndexDevice {
	devs := searchDevice(log)

	count, ret := ixml.DeviceGetCount()
	if ret != ixml.SUCCESS {
		log.Debugf("failed to get count: %v", ret)
		return nil
	}

	log.Debugf("devicecount: %d", count)

	indexMap := make(map[uint]IndexDevice, count)
	for i := uint(0); i < count; i++ {
		var device ixml.Device
		ret = ixml.DeviceGetHandleByIndex(i, &device)
		if ret != ixml.SUCCESS {
			log.Errorf("Unable to get device at index %d: %v", i, ret)
			return nil
		}

		minorID, ret := device.GetMinorNumber()
		if ret != ixml.SUCCESS {
			log.Errorf("Unable to get id of device at index %v: %v", minorID, ret)
			return nil
		}
		uuid, ret := device.GetUUID()
		if ret != ixml.SUCCESS {
			log.Errorf("Unable to get UUID of device at index %v: %v", i, ret)
			return nil
		}
		indexMap[i] = IndexDevice{
			Index:       i,
			UUID:        uuid,
			LinuxDevice: devs[minorID],
		}
	}

	return indexMap
}

func readHostVersions(log logger.Interface) (driverVersion, cudaVersion string) {
	if v, ret := ixml.SystemGetDriverVersion(); ret == ixml.SUCCESS {
		driverVersion = strings.TrimSpace(v)
	} else {
		log.Debugf("failed to get host driver version: %v", ret)
	}

	if v, ret := ixml.SystemGetCudaDriverVersion(); ret == ixml.SUCCESS {
		cudaVersion = formatCudaDriverVersion(v)
	} else {
		log.Debugf("failed to get host CUDA version: %v", ret)
	}
	return driverVersion, cudaVersion
}

// formatCudaDriverVersion converts an NVML-style CUDA version integer string
// (major*1000 + minor*10) into "major.minor".
func formatCudaDriverVersion(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return raw
	}
	major := n / 1000
	minor := (n % 1000) / 10
	if major == 0 {
		return raw
	}
	return fmt.Sprintf("%d.%d", major, minor)
}
