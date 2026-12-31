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

package toolkit

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/pelletier/go-toml"
	"github.com/urfave/cli/v2"
	"tags.cncf.io/container-device-interface/pkg/parser"

	apiconfig "gitee.com/deep-spark/ix-container-runtime/api/config/v1"
	"gitee.com/deep-spark/ix-container-runtime/cmd/ix-ctk-installer/container"
	"gitee.com/deep-spark/ix-container-runtime/internal/logger"
	"gitee.com/deep-spark/ix-container-runtime/pkg/ixcdi"
	transformroot "gitee.com/deep-spark/ix-container-runtime/pkg/ixcdi/transform/root"
	"gitee.com/deep-spark/ix-container-runtime/pkg/system/ixdevices"
)

const (
	// DefaultDriverRoot is the host CoreX install path.
	DefaultDriverRoot = "/usr/local/corex"

	configFileOverrideEnv = "IX_CTK_CONFIG_FILE_PATH"
	runtimeBinary         = "ix-container-runtime"
	ctkBinary             = "ix-ctk"
	cdiHookBinary         = "ix-cdi-hook"
	driverModuleName      = "iluvatar"
)

// Options are toolkit-install flags.
type Options struct {
	DriverRoot               string
	DriverRootCtrPath        string
	ContainerRuntimeMode     string
	ContainerRuntimeDebug    string
	ContainerRuntimeLogLevel string
	ContainerRuntimeRuntimes []string
	CDIEnabled               bool
	CDIOutputDir             string
	CDIKind                  string

	DevRoot        string
	DevRootCtrPath string

	createDeviceNodes []string

	acceptIXVisibleDevicesWhenUnprivileged bool
	acceptIXVisibleDevicesAsVolumeMounts   bool
}

// SetCreateDeviceNodes records --create-device-nodes values from the CLI.
func (opts *Options) SetCreateDeviceNodes(modes []string) {
	if opts == nil {
		return
	}
	opts.createDeviceNodes = modes
}

// Flags returns CLI flags for toolkit installation.
func Flags(opts *Options) []cli.Flag {
	return []cli.Flag{
		&cli.StringFlag{
			Name:        "driver-root",
			Value:       DefaultDriverRoot,
			Destination: &opts.DriverRoot,
			EnvVars:     []string{"IX_DRIVER_ROOT"},
		},
		&cli.StringFlag{
			Name:        "driver-root-ctr-path",
			Value:       DefaultDriverRoot,
			Destination: &opts.DriverRootCtrPath,
			EnvVars:     []string{"DRIVER_ROOT_CTR_PATH"},
		},
		&cli.StringFlag{
			Name:        "dev-root",
			Usage:       "Root where `/dev` is located. If this is not specified, `/` is assumed.",
			Destination: &opts.DevRoot,
			EnvVars:     []string{"IX_DEV_ROOT"},
		},
		&cli.StringFlag{
			Name:        "dev-root-ctr-path",
			Usage:       "Root where `/dev` is located in the installer container. If this is not specified, --dev-root is assumed.",
			Destination: &opts.DevRootCtrPath,
			EnvVars:     []string{"DEV_ROOT_CTR_PATH"},
		},
		&cli.StringFlag{
			Name:        "ix-container-runtime.mode",
			Destination: &opts.ContainerRuntimeMode,
			EnvVars:     []string{"IX_CONTAINER_RUNTIME_MODE"},
		},
		&cli.StringFlag{
			Name:        "ix-container-runtime.debug",
			Destination: &opts.ContainerRuntimeDebug,
			EnvVars:     []string{"IX_CONTAINER_RUNTIME_DEBUG"},
		},
		&cli.StringFlag{
			Name:        "ix-container-runtime.log-level",
			Destination: &opts.ContainerRuntimeLogLevel,
			EnvVars:     []string{"IX_CONTAINER_RUNTIME_LOG_LEVEL"},
		},
		&cli.StringSliceFlag{
			Name:    "ix-container-runtime.runtimes",
			EnvVars: []string{"IX_CONTAINER_RUNTIME_RUNTIMES"},
		},
		&cli.BoolFlag{
			Name:        "cdi-enabled",
			Aliases:     []string{"enable-cdi"},
			Usage:       "Generate a management cluster CDI specification after install",
			Destination: &opts.CDIEnabled,
			EnvVars:     []string{"CDI_ENABLED", "ENABLE_CDI"},
		},
		&cli.StringFlag{
			Name:        "cdi-output-dir",
			Value:       "/var/run/cdi",
			Destination: &opts.CDIOutputDir,
			EnvVars:     []string{"CDI_OUTPUT_DIR"},
		},
		&cli.StringFlag{
			Name:        "cdi-kind",
			Value:       "management.iluvatar.com/gpu",
			Destination: &opts.CDIKind,
			EnvVars:     []string{"CDI_KIND"},
		},
		&cli.StringSliceFlag{
			Name:    "create-device-nodes",
			Usage:   "(Only applicable with --cdi-enabled) specifies which device nodes should be created. If any one of the options is set to '' or 'none', no device nodes will be created.",
			Value:   cli.NewStringSlice("control"),
			EnvVars: []string{"CREATE_DEVICE_NODES"},
		},
		&cli.BoolFlag{
			Name:        "accept-ix-visible-devices-envvar-when-unprivileged",
			Usage:       "Set the accept-ix-visible-devices-envvar-when-unprivileged config option",
			Value:       true,
			Destination: &opts.acceptIXVisibleDevicesWhenUnprivileged,
			EnvVars:     []string{"ACCEPT_IX_VISIBLE_DEVICES_ENVVAR_WHEN_UNPRIVILEGED"},
		},
		&cli.BoolFlag{
			Name:        "accept-ix-visible-devices-as-volume-mounts",
			Usage:       "Set the accept-ix-visible-devices-as-volume-mounts config option",
			Destination: &opts.acceptIXVisibleDevicesAsVolumeMounts,
			EnvVars:     []string{"ACCEPT_IX_VISIBLE_DEVICES_AS_VOLUME_MOUNTS"},
		},
	}
}

// Installer copies toolkit binaries onto the host and writes config.toml.
type Installer struct {
	logger                logger.Interface
	sourceRoot            string
	toolkitRoot           string
	toolkitConfigFilePath string
}

// Option configures an Installer.
type Option func(*Installer)

// WithLogger sets the installer logger.
func WithLogger(log logger.Interface) Option {
	return func(i *Installer) {
		i.logger = log
	}
}

// WithSourceRoot sets the directory that contains the toolkit binaries.
func WithSourceRoot(root string) Option {
	return func(i *Installer) {
		i.sourceRoot = root
	}
}

// WithToolkitRoot sets the destination toolkit directory ($ROOT/toolkit).
func WithToolkitRoot(root string) Option {
	return func(i *Installer) {
		i.toolkitRoot = root
		if root != "" {
			i.toolkitConfigFilePath = filepath.Join(root, ".config", "ix-container-runtime", "config.toml")
		}
	}
}

// NewInstaller creates an Installer.
func NewInstaller(opts ...Option) *Installer {
	i := &Installer{}
	for _, opt := range opts {
		opt(i)
	}
	if i.logger == nil {
		i.logger = logger.New()
	}
	return i
}

// ValidateOptions checks install options.
func (t *Installer) ValidateOptions(opts *Options) error {
	if t == nil {
		return fmt.Errorf("toolkit installer is not initialized")
	}
	if t.toolkitRoot == "" {
		return fmt.Errorf("invalid --toolkit-root option: %v", t.toolkitRoot)
	}
	if isUnsafeToolkitRoot(t.toolkitRoot) {
		return fmt.Errorf("refusing to use unsafe toolkit root %q (must not be a system directory and must be a dedicated path)", t.toolkitRoot)
	}
	if opts.CDIEnabled {
		if opts.CDIOutputDir == "" {
			t.logger.Warningf("Skipping CDI spec generation (no output directory specified)")
			opts.CDIEnabled = false
		} else {
			vendor, class := parser.ParseQualifier(opts.CDIKind)
			if err := parser.ValidateVendorName(vendor); err != nil {
				return fmt.Errorf("invalid CDI vendor name: %v", err)
			}
			if err := parser.ValidateClassName(class); err != nil {
				return fmt.Errorf("invalid CDI class name: %v", err)
			}
		}
	}

	isDisabled := false
	for _, mode := range opts.createDeviceNodes {
		if mode != "" && mode != "none" && mode != "control" {
			return fmt.Errorf("invalid --create-device-nodes value: %v", mode)
		}
		if mode == "" || mode == "none" {
			isDisabled = true
			break
		}
	}
	if !opts.CDIEnabled && !isDisabled {
		t.logger.Infof("disabling device node creation since --cdi-enabled=false")
		isDisabled = true
	}
	if isDisabled {
		opts.createDeviceNodes = []string{}
	}

	return nil
}

// Install copies binaries into toolkitRoot and writes config files.
func (t *Installer) Install(c *cli.Context, opts *Options) error {
	if t == nil {
		return fmt.Errorf("toolkit installer is not initialized")
	}
	if isUnsafeToolkitRoot(t.toolkitRoot) {
		return fmt.Errorf("refusing to install into unsafe toolkit root %q", t.toolkitRoot)
	}
	t.logger.Infof("Installing IX container toolkit to '%v'", t.toolkitRoot)
	t.logger.Infof("Removing existing IX container toolkit installation")
	if err := os.RemoveAll(t.toolkitRoot); err != nil {
		return fmt.Errorf("error removing toolkit directory: %v", err)
	}

	if c != nil && c.IsSet("ix-container-runtime.runtimes") {
		opts.ContainerRuntimeRuntimes = c.StringSlice("ix-container-runtime.runtimes")
	}
	if c == nil || !c.IsSet("accept-ix-visible-devices-envvar-when-unprivileged") {
		if !opts.acceptIXVisibleDevicesWhenUnprivileged {
			opts.acceptIXVisibleDevicesWhenUnprivileged = true
		}
	}

	if err := t.installBinaries(opts); err != nil {
		return err
	}
	if err := t.installToolkitConfig(opts); err != nil {
		return fmt.Errorf("error installing IX container toolkit config: %v", err)
	}
	if err := t.createDeviceNodes(opts); err != nil {
		return fmt.Errorf("error creating device nodes: %v", err)
	}
	if err := t.generateCDISpec(opts); err != nil {
		return fmt.Errorf("error generating CDI specification: %v", err)
	}
	return nil
}

func (t *Installer) installBinaries(opts *Options) error {
	if err := os.MkdirAll(t.toolkitRoot, 0755); err != nil {
		return fmt.Errorf("error creating toolkit directory: %v", err)
	}

	ctkSrc, err := findExecutable(t.sourceRoot, ctkBinary)
	if err != nil {
		return err
	}
	hookSrc, err := findExecutable(t.sourceRoot, cdiHookBinary)
	if err != nil {
		return err
	}

	defaultRuntime := "runc"
	if len(opts.ContainerRuntimeRuntimes) > 0 {
		defaultRuntime = opts.ContainerRuntimeRuntimes[0]
	}

	for _, rt := range container.GetRuntimes() {
		name := filepath.Base(rt.Path)
		src, err := findExecutable(t.sourceRoot, name)
		if err != nil {
			return err
		}
		realName := name + ".real"
		if err := copyFile(src, filepath.Join(t.toolkitRoot, realName)); err != nil {
			return err
		}
		if err := writeRuntimeWrapper(t.toolkitRoot, name, realName, t.toolkitConfigFilePath, defaultRuntime); err != nil {
			return err
		}
	}

	if err := copyFile(ctkSrc, filepath.Join(t.toolkitRoot, ctkBinary)); err != nil {
		return err
	}
	if err := copyFile(hookSrc, filepath.Join(t.toolkitRoot, cdiHookBinary)); err != nil {
		return err
	}
	return nil
}

func (t *Installer) installToolkitConfig(opts *Options) error {
	if err := os.MkdirAll(filepath.Dir(t.toolkitConfigFilePath), 0755); err != nil {
		return fmt.Errorf("could not create required directories: %v", err)
	}

	mode := opts.ContainerRuntimeMode
	if mode == "" {
		mode = "legacy"
	}
	cfg, err := toolkitConfig(opts, mode)
	if err != nil {
		return err
	}
	contents, err := toml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("could not marshal config: %v", err)
	}
	t.logger.Infof("Installing IX container toolkit config '%v'", t.toolkitConfigFilePath)
	return os.WriteFile(t.toolkitConfigFilePath, contents, 0644)
}

func toolkitConfig(opts *Options, mode string) (*apiconfig.Config, error) {
	cfg, err := apiconfig.GetDefault()
	if err != nil {
		return nil, fmt.Errorf("could not create default config: %v", err)
	}
	if opts.DriverRoot != "" {
		cfg.DriverRoot = opts.DriverRoot
	}
	cfg.IXContainerRuntimeConfig.Mode = mode
	if opts.ContainerRuntimeDebug != "" {
		cfg.IXContainerRuntimeConfig.DebugFilePath = opts.ContainerRuntimeDebug
	}
	if opts.ContainerRuntimeLogLevel != "" {
		cfg.IXContainerRuntimeConfig.LogLevel = opts.ContainerRuntimeLogLevel
	}
	if len(opts.ContainerRuntimeRuntimes) > 0 {
		cfg.IXContainerRuntimeConfig.Runtimes = opts.ContainerRuntimeRuntimes
	}
	cfg.AcceptDeviceListAsVolumeMounts = opts.acceptIXVisibleDevicesAsVolumeMounts
	cfg.AcceptEnvvarUnprivileged = opts.acceptIXVisibleDevicesWhenUnprivileged
	return cfg, nil
}

func (t *Installer) generateCDISpec(opts *Options) error {
	if !opts.CDIEnabled {
		return nil
	}
	t.logger.Infof("Generating CDI spec for management containers to %s (driver-root-ctr-path=%s driver-root=%s)",
		opts.CDIOutputDir, opts.DriverRootCtrPath, opts.DriverRoot)
	if err := os.MkdirAll(opts.CDIOutputDir, 0755); err != nil {
		return fmt.Errorf("failed to create CDI output directory: %v", err)
	}

	vendor, class := parser.ParseQualifier(opts.CDIKind)
	driverRoot := opts.DriverRootCtrPath
	if driverRoot == "" {
		driverRoot = opts.DriverRoot
	}
	lib, err := ixcdi.New(
		ixcdi.WithLogger(t.logger),
		ixcdi.WithMode(ixcdi.ModeManagement),
		ixcdi.WithDriverRoot(driverRoot),
		ixcdi.WithDevRoot(opts.DevRootCtrPath),
		ixcdi.WithIxCDIHookPath(filepath.Join(t.toolkitRoot, cdiHookBinary)),
		ixcdi.WithVendor(vendor),
		ixcdi.WithClass(class),
	)
	if err != nil {
		return fmt.Errorf("failed to create CDI library: %v", err)
	}
	spec, err := lib.GetSpec()
	if err != nil {
		return fmt.Errorf("failed to generate CDI spec: %v", err)
	}

	transformer := transformroot.NewDriverTransformer(
		transformroot.WithDriverRoot(driverRoot),
		transformroot.WithTargetDriverRoot(opts.DriverRoot),
		transformroot.WithDevRoot(opts.DevRootCtrPath),
		transformroot.WithTargetDevRoot(opts.DevRoot),
	)
	if err := transformer.Transform(spec.Raw()); err != nil {
		return fmt.Errorf("failed to transform driver root in CDI spec: %v", err)
	}

	name := strings.ReplaceAll(vendor+"-"+class+".yaml", "/", "-")
	if err := spec.Save(filepath.Join(opts.CDIOutputDir, name)); err != nil {
		return fmt.Errorf("failed to save CDI spec: %v", err)
	}
	return nil
}

func (t *Installer) createDeviceNodes(opts *Options) error {
	modes := opts.createDeviceNodes
	if len(modes) == 0 {
		return nil
	}

	devRoot := opts.resolvedDevRoot()
	devices, err := ixdevices.New(
		ixdevices.WithLogger(t.logger),
		ixdevices.WithDevRoot(devRoot),
	)
	if err != nil {
		return fmt.Errorf("failed to create device helper: %v", err)
	}

	for _, mode := range modes {
		t.logger.Infof("Creating %v device nodes at %v", mode, devRoot)
		if mode != "control" {
			t.logger.Warningf("Unrecognised device mode: %v", mode)
			continue
		}
		if err := devices.CreateControlDevices(); err != nil {
			return fmt.Errorf("failed to create control device nodes: %v", err)
		}
	}
	return nil
}

func (opts *Options) resolvedDevRoot() string {
	if opts.DevRootCtrPath != "" {
		return opts.DevRootCtrPath
	}
	if opts.DevRoot != "" {
		return opts.DevRoot
	}
	return "/"
}

func isUnsafeToolkitRoot(root string) bool {
	if root == "" {
		return true
	}
	cleaned := filepath.Clean(root)
	if cleaned == "/" {
		return true
	}
	for _, d := range []string{
		"/usr", "/usr/local", "/etc", "/bin", "/sbin",
		"/lib", "/lib64", "/var", "/boot", "/dev",
		"/proc", "/sys", "/root", "/home", "/opt",
	} {
		if cleaned == d {
			return true
		}
	}
	return false
}

func findExecutable(root, name string) (string, error) {
	candidates := []string{
		filepath.Join(root, name),
		filepath.Join(root, "bin", name),
		filepath.Join(root, "usr", "bin", name),
		filepath.Join(root, "usr", "local", "bin", name),
	}
	for _, path := range candidates {
		info, err := os.Stat(path)
		if err != nil {
			continue
		}
		if info.IsDir() {
			continue
		}
		return path, nil
	}
	return "", fmt.Errorf("could not find %q under %s", name, root)
}

func copyFile(src, dest string) error {
	in, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("error opening source %s: %w", src, err)
	}
	defer in.Close()

	info, err := in.Stat()
	if err != nil {
		return err
	}

	out, err := os.OpenFile(dest, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, info.Mode())
	if err != nil {
		return fmt.Errorf("error creating destination %s: %w", dest, err)
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		return fmt.Errorf("error copying %s to %s: %w", src, dest, err)
	}
	return nil
}

func writeRuntimeWrapper(destDir, wrapperName, realName, configPath, defaultRuntime string) error {
	content := fmt.Sprintf(`#! /bin/sh
cat /proc/modules | grep -e "^%s " >/dev/null 2>&1
if [ "${?}" != "0" ]; then
	echo "iluvatar driver modules are not yet loaded, invoking %s directly" >&2
	exec %s "$@"
fi
PATH=%s:$PATH \
%s=%s \
	%s/%s \
		"$@"
`, driverModuleName, defaultRuntime, defaultRuntime, destDir, configFileOverrideEnv, configPath, destDir, realName)
	path := filepath.Join(destDir, wrapperName)
	return os.WriteFile(path, []byte(content), 0755)
}
