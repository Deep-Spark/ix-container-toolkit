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

package container

import (
	"errors"
	"fmt"
	"os"
	"os/exec"

	"github.com/sirupsen/logrus"

	"gitee.com/deep-spark/ix-container-runtime/pkg/config/engine"
)

const (
	restartModeNone    = "none"
	restartModeSignal  = "signal"
	restartModeSystemd = "systemd"
)

// Options are shared flags for configuring a container engine from the installer.
type Options struct {
	DropInConfig         string
	DropInConfigHostPath string
	TopLevelConfigPath   string
	Socket               string
	EnableCDI            bool
	RuntimeName          string
	RuntimeDir           string
	SetAsDefault         bool
	RestartMode          string
	HostRootMount        string
}

// Configure adds Iluvatar runtimes to cfg and flushes it.
func (o Options) Configure(cfg engine.Interface) error {
	if err := o.UpdateConfig(cfg); err != nil {
		return fmt.Errorf("unable to update config: %v", err)
	}
	return o.Flush(cfg)
}

// Unconfigure reverts engine config only: RevertConfig, flush, and remove the
// drop-in file when set. It does not delete the toolkit install directory
// ($ROOT/toolkit); that matches nvidia-ctk-installer cleanup semantics.
func (o Options) Unconfigure(cfg engine.Interface) error {
	if err := o.RevertConfig(cfg); err != nil {
		return fmt.Errorf("unable to update config: %v", err)
	}
	if err := o.Flush(cfg); err != nil {
		return err
	}
	if o.DropInConfig == "" {
		return nil
	}
	err := os.Remove(o.DropInConfig)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("failed to remove drop-in config file: %w", err)
	}
	return nil
}

// Flush writes cfg to the drop-in path when set, otherwise the top-level config.
func (o Options) Flush(cfg engine.Interface) error {
	backups, err := engine.BackupExistingFiles(o.TopLevelConfigPath)
	if err != nil {
		return fmt.Errorf("backup runtime config: %w", err)
	}
	for _, backup := range backups {
		logrus.Infof("Backed up runtime config to %v", backup)
	}

	filepath := o.DropInConfig
	if filepath == "" {
		filepath = o.TopLevelConfigPath
	}
	logrus.Infof("Flushing config to %v", filepath)
	n, err := cfg.Save(filepath)
	if err != nil {
		return fmt.Errorf("unable to flush config: %v", err)
	}
	if n == 0 {
		logrus.Infof("Config file is empty, removed")
	}
	return nil
}

// UpdateConfig adds the Iluvatar runtimes (and optional CDI enablement) to cfg.
func (o Options) UpdateConfig(cfg engine.Interface) error {
	runtimes := GetRuntimes(
		WithIluvatarRuntimeName(o.RuntimeName),
		WithSetAsDefault(o.SetAsDefault),
		WithRoot(o.RuntimeDir),
	)
	for name, runtime := range runtimes {
		if err := cfg.AddRuntime(name, runtime.Path, runtime.SetAsDefault); err != nil {
			return fmt.Errorf("failed to update runtime %q: %v", name, err)
		}
	}
	if o.EnableCDI {
		cfg.EnableCDI()
	}
	return nil
}

// RevertConfig removes the Iluvatar runtimes from cfg.
func (o Options) RevertConfig(cfg engine.Interface) error {
	runtimes := GetRuntimes(
		WithIluvatarRuntimeName(o.RuntimeName),
		WithSetAsDefault(o.SetAsDefault),
		WithRoot(o.RuntimeDir),
	)
	for name := range runtimes {
		if err := cfg.RemoveRuntime(name); err != nil {
			return fmt.Errorf("failed to remove runtime %q: %v", name, err)
		}
	}
	return nil
}

// Restart restarts the named service using the selected restart mode.
func (o Options) Restart(service string, withSignal func(string) error) error {
	switch o.RestartMode {
	case restartModeNone:
		logrus.Warningf("Skipping restart of %v due to --restart-mode=%v", service, o.RestartMode)
		return nil
	case restartModeSignal:
		return withSignal(o.Socket)
	case restartModeSystemd:
		return o.SystemdRestart(service)
	}
	return fmt.Errorf("invalid restart mode specified: %v", o.RestartMode)
}

// SystemdRestart runs systemctl restart, optionally chrooted into the host root.
func (o Options) SystemdRestart(service string) error {
	var args []string
	msg := ""
	if o.HostRootMount != "" {
		msg = " on host"
		args = append(args, "chroot", o.HostRootMount)
	}
	args = append(args, "systemctl", "restart", service)
	logrus.Infof("Restarting %v%v using systemd: %v", service, msg, args)
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("error restarting %v using systemd: %v", service, err)
	}
	return nil
}
