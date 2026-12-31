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

package generate

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"gitee.com/deep-spark/ix-container-runtime/internal/config"
	"gitee.com/deep-spark/ix-container-runtime/pkg/ixcdi"
	"gitee.com/deep-spark/ix-container-runtime/pkg/ixcdi/spec"
	"gitee.com/deep-spark/ix-container-runtime/pkg/ixcdi/transform"
	cdiparser "tags.cncf.io/container-device-interface/pkg/parser"
	"github.com/urfave/cli/v2"
)

const (
	allDeviceName          = "all"
	defaultIxCDIHookPath   = "/usr/local/bin/ix-cdi-hook"
)

type command struct{}

type options struct {
	output               string
	format               string
	deviceNameStrategies cli.StringSlice
	vendor               string
	class                string
	driverRoot           string
	devRoot              string
	ixCDIHookPath        string
	ldconfigPath         string
	disabledHooks        cli.StringSlice
	enabledHooks         cli.StringSlice
	noAllDevice          bool
	deviceIDs            cli.StringSlice
}

func NewCommand() *cli.Command {
	c := command{}
	return c.build()
}

func (m command) build() *cli.Command {
	opts := options{}

	c := cli.Command{
		Name:  "generate",
		Usage: "Generate CDI specifications for use with CDI-enabled runtimes",
		Action: func(c *cli.Context) error {
			if err := m.validateFlags(&opts); err != nil {
				return err
			}
			return m.run(c, &opts)
		},
	}

	c.Flags = []cli.Flag{
		&cli.StringFlag{
			Name:        "output",
			Usage:       "Specify the file to output the generated CDI specification to. If this is '' the specification is output to STDOUT",
			Destination: &opts.output,
			EnvVars:     []string{"IX_CTK_CDI_OUTPUT_FILE_PATH"},
		},
		&cli.StringFlag{
			Name:        "format",
			Usage:       "The output format for the generated spec [json | yaml]. This overrides the format defined by the output file extension (if specified).",
			Value:       spec.FormatYAML,
			Destination: &opts.format,
			EnvVars:     []string{"IX_CTK_CDI_GENERATE_OUTPUT_FORMAT"},
		},
		&cli.StringSliceFlag{
			Name:        "device-name-strategy",
			Usage:       "Specify the strategy for generating device names. If this is specified multiple times, the devices will be duplicated for each strategy. One of [index | uuid | type-index]",
			Value:       cli.NewStringSlice(ixcdi.DeviceNameStrategyIndex, ixcdi.DeviceNameStrategyUUID),
			Destination: &opts.deviceNameStrategies,
			EnvVars:     []string{"IX_CTK_CDI_GENERATE_DEVICE_NAME_STRATEGIES"},
		},
		&cli.StringFlag{
			Name:        "vendor",
			Aliases:     []string{"cdi-vendor"},
			Usage:       "the vendor string to use for the generated CDI specification.",
			Value:       "iluvatar.com",
			Destination: &opts.vendor,
			EnvVars:     []string{"IX_CTK_CDI_GENERATE_VENDOR"},
		},
		&cli.StringFlag{
			Name:        "class",
			Aliases:     []string{"cdi-class"},
			Usage:       "the class string to use for the generated CDI specification.",
			Value:       "gpu",
			Destination: &opts.class,
			EnvVars:     []string{"IX_CTK_CDI_GENERATE_CLASS"},
		},
		&cli.StringFlag{
			Name:        "driver-root",
			Usage:       "Specify the GPU driver root to use when discovering entities for the CDI specification.",
			Destination: &opts.driverRoot,
			EnvVars:     []string{"IX_CTK_DRIVER_ROOT"},
		},
		&cli.StringFlag{
			Name:        "dev-root",
			Usage:       "Specify the root where `/dev` is located. If this is not specified, `/` is assumed.",
			Destination: &opts.devRoot,
			EnvVars:     []string{"IX_CTK_DEV_ROOT"},
		},
		&cli.StringFlag{
			Name:        "ix-cdi-hook-path",
			Aliases:     []string{"ix-ctk-path"},
			Usage:       "Specify the path to use for the ix-cdi-hook in the generated CDI specification.",
			Destination: &opts.ixCDIHookPath,
			EnvVars:     []string{"IX_CTK_CDI_HOOK_PATH"},
		},
		&cli.StringFlag{
			Name:        "ldconfig-path",
			Usage:       "Specify the path to use for ldconfig in the generated CDI specification",
			Destination: &opts.ldconfigPath,
			EnvVars:     []string{"IX_CTK_CDI_GENERATE_LDCONFIG_PATH"},
		},
		&cli.StringSliceFlag{
			Name:        "disable-hook",
			Aliases:     []string{"disable-hooks"},
			Usage:       "specify a specific hook to skip when generating CDI specifications. The special hook name 'all' disables every hook.",
			Destination: &opts.disabledHooks,
			EnvVars:     []string{"IX_CTK_CDI_GENERATE_DISABLED_HOOKS"},
		},
		&cli.StringSliceFlag{
			Name:        "enable-hook",
			Aliases:     []string{"enable-hooks"},
			Usage:       "Explicitly enable a hook in the generated CDI specification. This overrides disabled hooks.",
			Destination: &opts.enabledHooks,
			EnvVars:     []string{"IX_CTK_CDI_GENERATE_ENABLED_HOOKS"},
		},
		&cli.BoolFlag{
			Name:        "no-all-device",
			Usage:       "Don't generate an `all` device for the resultant spec",
			Destination: &opts.noAllDevice,
			EnvVars:     []string{"IX_CTK_CDI_GENERATE_NO_ALL_DEVICE"},
		},
		&cli.StringSliceFlag{
			Name:        "device-id",
			Aliases:     []string{"device-ids", "device", "devices"},
			Usage:       "Restrict generation to the specified device identifiers. The special ID 'none' emits no GPU devices (common edits only).",
			Value:       cli.NewStringSlice("all"),
			Destination: &opts.deviceIDs,
			EnvVars:     []string{"IX_CTK_CDI_GENERATE_DEVICE_IDS"},
		},
	}

	return &c
}

func (m command) validateFlags(opts *options) error {
	opts.format = strings.ToLower(opts.format)
	switch opts.format {
	case spec.FormatJSON, spec.FormatYAML:
	default:
		return fmt.Errorf("invalid output format: %v", opts.format)
	}

	for _, strategy := range opts.deviceNameStrategies.Value() {
		if _, err := ixcdi.NewDeviceNamer(strategy); err != nil {
			return err
		}
	}

	if outputFileFormat := formatFromFilename(opts.output); outputFileFormat != "" && opts.format == spec.FormatYAML {
		opts.format = outputFileFormat
	}

	if err := cdiparser.ValidateVendorName(opts.vendor); err != nil {
		return fmt.Errorf("invalid CDI vendor name: %v", err)
	}
	if err := cdiparser.ValidateClassName(opts.class); err != nil {
		return fmt.Errorf("invalid CDI class name: %v", err)
	}

	for _, hook := range opts.enabledHooks.Value() {
		if hook == "all" {
			return fmt.Errorf("enabling all hooks is not supported")
		}
	}

	ids := opts.deviceIDs.Value()
	for _, id := range ids {
		if id == "none" && !opts.noAllDevice {
			opts.noAllDevice = true
		}
	}
	return nil
}

func (m command) run(c *cli.Context, opts *options) error {
	cfg, err := config.LoadConfig()
	if err != nil {
		return err
	}

	spec, err := m.generateSpec(opts, cfg)
	if err != nil {
		return fmt.Errorf("failed to generate CDI spec: %v", err)
	}

	log.Printf("Generated CDI spec with version %v", spec.Raw().Version)

	if opts.output == "" {
		_, err := spec.WriteTo(os.Stdout)
		if err != nil {
			return fmt.Errorf("failed to write CDI spec to STDOUT: %v", err)
		}
		return nil
	}

	return spec.Save(opts.output)
}

func (m command) generateSpec(opts *options, cfg *config.Config) (spec.Interface, error) {
	var deviceNamers []ixcdi.DeviceNamer
	for _, strategy := range opts.deviceNameStrategies.Value() {
		deviceNamer, err := ixcdi.NewDeviceNamer(strategy)
		if err != nil {
			return nil, fmt.Errorf("failed to create device namer: %v", err)
		}
		deviceNamers = append(deviceNamers, deviceNamer)
	}

	driverRoot := opts.driverRoot
	if driverRoot == "" && cfg != nil {
		driverRoot = cfg.GetDriverRoot()
	}

	ldconfigPath := opts.ldconfigPath
	if ldconfigPath == "" && cfg != nil {
		ldconfigPath = cfg.NormalizeLDConfigPath()
	}

	cdiOptions := []ixcdi.Option{
		ixcdi.WithDeviceNamers(deviceNamers...),
		ixcdi.WithVendor(opts.vendor),
		ixcdi.WithClass(opts.class),
		ixcdi.WithDriverRoot(driverRoot),
		ixcdi.WithDevRoot(opts.devRoot),
		ixcdi.WithIxCDIHookPath(resolveIxCDIHookPath(opts.ixCDIHookPath)),
		ixcdi.WithLdconfigPath(ldconfigPath),
		ixcdi.WithDisabledHooks(opts.disabledHooks.Value()...),
		ixcdi.WithEnabledHooks(opts.enabledHooks.Value()...),
	}
	if cfg != nil {
		cdiOptions = append(cdiOptions,
			ixcdi.WithLibraryPath(cfg.LibraryPath()),
			ixcdi.WithSupportedDriverCapabilities(cfg.SupportedDriverCapabilities),
		)
	}

	cdilib, err := ixcdi.New(cdiOptions...)
	if err != nil {
		return nil, fmt.Errorf("failed to create CDI library: %v", err)
	}

	deviceIDs := opts.deviceIDs.Value()
	if len(deviceIDs) == 0 {
		deviceIDs = []string{"all"}
	}

	deviceSpecs, err := cdilib.GetDeviceSpecsByID(deviceIDs...)
	if err != nil {
		return nil, fmt.Errorf("failed to create device CDI specs: %v", err)
	}

	commonEdits, err := cdilib.GetCommonEdits()
	if err != nil {
		return nil, fmt.Errorf("failed to create edits common for entities: %v", err)
	}

	specOpts := []spec.Option{
		spec.WithVendor(opts.vendor),
		spec.WithClass(opts.class),
		spec.WithDeviceSpecs(deviceSpecs),
		spec.WithEdits(*commonEdits.ContainerEdits),
		spec.WithFormat(opts.format),
		spec.WithPermissions(0644),
	}
	if !opts.noAllDevice {
		specOpts = append(specOpts, spec.WithMergedDeviceOptions(
			transform.WithName(allDeviceName),
			transform.WithSkipIfExists(true),
		))
	}

	return spec.New(specOpts...)
}

func formatFromFilename(filename string) string {
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".json":
		return spec.FormatJSON
	case ".yaml", ".yml":
		return spec.FormatYAML
	}
	return ""
}

func resolveIxCDIHookPath(path string) string {
	if path != "" {
		return path
	}
	if p, err := exec.LookPath("ix-cdi-hook"); err == nil {
		return p
	}
	return defaultIxCDIHookPath
}
