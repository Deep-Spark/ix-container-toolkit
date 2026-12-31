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
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"gitee.com/deep-spark/ix-container-runtime/internal/config/image"
	"gitee.com/deep-spark/ix-container-runtime/internal/logger"
	"gitee.com/deep-spark/ix-container-runtime/internal/oci"
	"github.com/opencontainers/runtime-spec/specs-go"
	"golang.org/x/sys/unix"
)

var (
	deviceName = "iluvatar"
	devicePath = "/dev"

	wildcardDevice = "a"
	blockDevice    = "b"
	charDevice     = "c"
	fifoDevice     = "p"

	ErrNotADevice = errors.New("not a device node")
)

type graphicsModifier struct {
	addDevice []specs.LinuxDevice
}

func (g graphicsModifier) Modify(spec *specs.Spec) error {
	if spec == nil || len(g.addDevice) == 0 {
		return nil
	}
	if spec.Linux == nil {
		spec.Linux = &specs.Linux{}
	}
	if spec.Linux.Resources == nil {
		spec.Linux.Resources = &specs.LinuxResources{}
	}

	for _, d := range g.addDevice {
		spec.Linux.Devices = append(spec.Linux.Devices, d)
		dev := new(specs.LinuxDevice)
		*dev = d
		spec.Linux.Resources.Devices = append(spec.Linux.Resources.Devices, specs.LinuxDeviceCgroup{
			Allow:  true,
			Type:   dev.Type,
			Major:  &dev.Major,
			Minor:  &dev.Minor,
			Access: "rwm",
		})
	}
	return nil
}

func generateDevFromStr(log logger.Interface, devmap map[uint]IndexDevice, val string) *specs.LinuxDevice {
	var ret specs.LinuxDevice
	var dev IndexDevice
	var ok bool

	indexValue := strings.TrimPrefix(val, "gpu")
	if i, err := strconv.Atoi(indexValue); err == nil && i >= 0 {
		dev, ok = devmap[uint(i)]
	} else {
		for _, candidate := range devmap {
			if strings.EqualFold(candidate.UUID, val) {
				dev = candidate
				ok = true
				break
			}
		}
	}

	if !ok {
		log.Warningf("Wrong parameter: %v", val)
		return nil
	}
	ret = dev.LinuxDevice
	strIdx := strconv.Itoa(int(dev.Minor))
	ret.Path = devicePath + "/" + deviceName + strIdx
	return &ret
}

func getGPUDevice(log logger.Interface, devmap map[uint]IndexDevice, cudaImage image.CUDA) []specs.LinuxDevice {
	var ret []specs.LinuxDevice
	devices := cudaImage.VisibleDevices()
	if len(devices) == 0 {
		return nil
	} else if len(devices) == 1 {
		val := devices[0]
		switch val {
		case "all":
			for _, dev := range devmap {
				ret = append(ret, dev.LinuxDevice)
			}
			return ret
		case "void":
			return nil
		case "none":
			return nil
		default:
			dev := generateDevFromStr(log, devmap, val)
			if dev != nil {
				ret = append(ret, *dev)
				return ret
			} else {
				return nil
			}
		}
	}

	for _, v := range devices {
		dev := generateDevFromStr(log, devmap, v)
		if dev != nil {
			ret = append(ret, *dev)
		}
	}
	return ret
}

func NewGraphicsModifier(log logger.Interface, img image.CUDA, devices map[uint]IndexDevice) oci.SpecModifier {
	if len(devices) == 0 {
		log.Debugf("No graphics modifier required")
		return nil
	}

	allDevices := getGPUDevice(log, devices, img)
	if len(allDevices) > 0 {
		allDevices = append(allDevices, getCommonDevices(log)...)
	}

	return graphicsModifier{
		addDevice: allDevices,
	}
}

func getCommonDevices(log logger.Interface) []specs.LinuxDevice {
	var devices []specs.LinuxDevice

	// necessary devices for driver 4.4.0
	commonDevicePaths := []string{
		"/dev/itrctl",
	}

	for _, path := range commonDevicePaths {
		dev, err := getDeviceInfo(path)
		if err != nil {
			log.Warningf("Failed to get device %s: %v", path, err)
			continue
		}
		devices = append(devices, dev)
		log.Debugf("Added common device: %s", path)
	}

	return devices
}

func searchDevice(log logger.Interface) map[int]specs.LinuxDevice {
	ret := make(map[int]specs.LinuxDevice)
	libRegEx, e := regexp.Compile(deviceName + "[0-9]")
	if e != nil {
		log.Errorf("%v", e)
		return nil
	}
	e = filepath.Walk(devicePath, func(path string, info os.FileInfo, err error) error {
		if err == nil && libRegEx.MatchString(info.Name()) {
			dev, err := getDeviceInfo(path)
			if err != nil {
				return err
			}
			ret[int(dev.Minor)] = dev
		}
		return nil
	})

	if e != nil {
		log.Warningf("error for walk:%v\n", e)
		return nil
	}

	return ret
}

func getDeviceInfo(devicePath string) (specs.LinuxDevice, error) {
	var stat unix.Stat_t
	if err := unix.Lstat(devicePath, &stat); err != nil {
		return specs.LinuxDevice{}, err
	}

	var (
		devNumber = uint64(stat.Rdev)
		major     = unix.Major(devNumber)
		minor     = unix.Minor(devNumber)
		mode      = stat.Mode
		devType   string
	)

	switch mode & unix.S_IFMT {
	case unix.S_IFBLK:
		devType = blockDevice
	case unix.S_IFCHR:
		devType = charDevice
	case unix.S_IFIFO:
		devType = fifoDevice
	default:
		return specs.LinuxDevice{}, ErrNotADevice
	}

	fm := os.FileMode(mode &^ unix.S_IFMT)
	return specs.LinuxDevice{
		Type:     devType,
		Path:     devicePath,
		Major:    int64(major),
		Minor:    int64(minor),
		FileMode: &fm,
		UID:      &stat.Uid,
		GID:      &stat.Gid,
	}, nil
}
