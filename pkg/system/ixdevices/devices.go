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

package ixdevices

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gitee.com/deep-spark/ix-container-runtime/internal/logger"
)

const (
	// ControlDevice is the Iluvatar control node (driver CTRL_DEV_NAME).
	ControlDevice = "itrctl"
	// ControlDeviceMinor matches MKDEV(itr_ctrl_major, 0) in the KMD.
	ControlDeviceMinor = 0

	procDevicesPath = "/proc/devices"
)

// Interface creates Iluvatar device nodes under a configured /dev root.
type Interface struct {
	logger      logger.Interface
	devRoot     string
	devicesPath string
	mknoder
}

// New constructs an Interface.
func New(opts ...Option) (*Interface, error) {
	i := &Interface{}
	for _, opt := range opts {
		opt(i)
	}
	if i.logger == nil {
		i.logger = logger.New()
	}
	if i.devRoot == "" {
		i.devRoot = "/"
	}
	if i.devicesPath == "" {
		i.devicesPath = procDevicesPath
	}
	if i.mknoder == nil {
		i.mknoder = &mknodUnix{logger: i.logger}
	}
	return i, nil
}

// CreateControlDevices creates /dev/itrctl at the configured devRoot.
func (m *Interface) CreateControlDevices() error {
	return m.CreateDevice(ControlDevice)
}

// CreateDevice creates the named Iluvatar device node.
func (m *Interface) CreateDevice(node string) error {
	node = filepath.Base(node)
	if node != ControlDevice {
		return fmt.Errorf("unsupported device node %q", node)
	}
	major, err := m.controlMajor()
	if err != nil {
		return err
	}
	return m.createDeviceNode(filepath.Join("dev", node), major, ControlDeviceMinor)
}

func (m *Interface) createDeviceNode(rel string, major, minor int) error {
	path := filepath.Join(m.devRoot, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("failed to create directory for %s: %w", path, err)
	}
	return m.Mknod(path, major, minor)
}

func (m *Interface) controlMajor() (int, error) {
	f, err := os.Open(m.devicesPath)
	if err != nil {
		return 0, fmt.Errorf("error opening devices file: %w", err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		name, major, err := parseProcDeviceLine(scanner.Text())
		if err != nil {
			continue
		}
		if name == ControlDevice {
			return major, nil
		}
	}
	if err := scanner.Err(); err != nil {
		return 0, fmt.Errorf("error reading devices file: %w", err)
	}
	return 0, fmt.Errorf("control device %q not found in %s", ControlDevice, m.devicesPath)
}

func parseProcDeviceLine(line string) (string, int, error) {
	trimmed := strings.TrimSpace(line)
	var name string
	var major int
	n, _ := fmt.Sscanf(trimmed, "%d %s", &major, &name)
	if n == 2 {
		return name, major, nil
	}
	return "", 0, fmt.Errorf("unparsable line: %v", line)
}
