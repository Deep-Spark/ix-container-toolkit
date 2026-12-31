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

package configure

import (
	"fmt"
	"log"
	"path/filepath"

	"gitee.com/deep-spark/ix-container-runtime/internal/logger"
	"gitee.com/deep-spark/ix-container-runtime/pkg/config/engine"
	"gitee.com/deep-spark/ix-container-runtime/pkg/config/engine/containerd"
	"gitee.com/deep-spark/ix-container-runtime/pkg/config/engine/crio"
	"gitee.com/deep-spark/ix-container-runtime/pkg/config/engine/docker"
	"github.com/urfave/cli/v2"
)

const (
	defaultRuntime                  = "docker"
	defaultContainerdConfigFilePath = "/etc/containerd/config.toml"
	defaultCrioConfigFilePath       = "/etc/crio/crio.conf"
	defaultDockerConfigFilePath     = "/etc/docker/daemon.json"

	defaultContainerdDropInConfigFilePath = "/etc/containerd/conf.d/99-iluvatar.toml"
	defaultCrioDropInConfigFilePath       = "/etc/crio/crio.conf.d/99-iluvatar.toml"

	runtimeSpecificDefault = "RUNTIME_SPECIFIC_DEFAULT"
)

type command struct {
}

// NewCommand constructs a configure command with the specified logger
func NewCommand() *cli.Command {
	c := command{}
	return c.build()
}

func (m command) build() *cli.Command {
	config := newConfig()

	configure := cli.Command{
		Name:  "configure",
		Usage: "Add a runtime to the specified container engine",
		Before: func(c *cli.Context) error {
			return config.applyDefaults()
		},
		Action: func(c *cli.Context) error {
			return ConfigureRuntime(config)
		},
	}

	configure.Flags = []cli.Flag{
		&cli.StringFlag{
			Name:        "runtime",
			Aliases:     []string{"r"},
			Usage:       "Specify the runtime to configure; one of [containerd, crio, docker]",
			Value:       defaultRuntime,
			Destination: &config.runtime,
		},
		&cli.BoolFlag{
			Name:        "ix-set-as-default",
			Aliases:     []string{"set-as-default"},
			Usage:       "set the Iluvatar runtime as the default runtime",
			Destination: &config.setAsDefault,
		},
		&cli.BoolFlag{
			Name:        "dry-run",
			Usage:       "update the runtime configuration as required but don't write changes to disk",
			Destination: &config.dryRun,
		},
		&cli.StringFlag{
			Name:        "ix-runtime-path",
			Aliases:     []string{"runtime-path"},
			Usage:       "specify the path to the ix runtime executable",
			Value:       engine.DefaultRuntimePath,
			Destination: &config.path,
		},
		&cli.StringFlag{
			Name:        "config",
			Usage:       "Path to the config file to update",
			Destination: &config.configFilePath,
		},
		&cli.StringFlag{
			Name:        "drop-in-config",
			Usage:       "path to the Iluvatar-specific config file to create. When specified, runtime configurations are saved to this file instead of modifying the main config file. An empty value writes in-place to --config.",
			Value:       runtimeSpecificDefault,
			Destination: &config.dropInConfigPath,
		},
		&cli.BoolFlag{
			Name:        "cdi.enabled",
			Aliases:     []string{"cdi.enable", "enable-cdi"},
			Usage:       "Enable CDI in the configured container engine",
			Destination: &config.cdiEnabled,
		},
		&cli.BoolFlag{
			Name:        "skip-config-backup",
			Usage:       "Do not copy the main runtime config file (--config) to .iluvatar-backup-<timestamp> before writing changes",
			Destination: &config.skipConfigBackup,
		},
	}
	return &configure
}

type config struct {
	runtime          string
	configFilePath   string
	dropInConfigPath string
	setAsDefault     bool
	dryRun           bool
	path             string
	cdiEnabled       bool
	skipConfigBackup bool
}

func newConfig() config {
	return config{}
}

func (c *config) applyDefaults() error {
	switch c.runtime {
	case "containerd", "crio", "docker":
	default:
		return fmt.Errorf("unrecognized runtime '%v'", c.runtime)
	}

	if c.dropInConfigPath == runtimeSpecificDefault {
		switch c.runtime {
		case "containerd":
			c.dropInConfigPath = defaultContainerdDropInConfigFilePath
		case "crio":
			c.dropInConfigPath = defaultCrioDropInConfigFilePath
		case "docker":
			c.dropInConfigPath = ""
		}
	}

	return c.validate()
}

func (c *config) validate() error {
	if c.dropInConfigPath != "" && c.runtime == "docker" {
		return fmt.Errorf("runtime %v does not support drop-in configs", c.runtime)
	}
	if c.dropInConfigPath != "" && !filepath.IsAbs(c.dropInConfigPath) {
		return fmt.Errorf("the drop-in-config path %q is not an absolute path", c.dropInConfigPath)
	}
	return nil
}

func (c *config) resolveConfigFilePath() string {
	if c.configFilePath != "" {
		return c.configFilePath
	}
	switch c.runtime {
	case "containerd":
		return defaultContainerdConfigFilePath
	case "crio":
		return defaultCrioConfigFilePath
	case "docker":
		return defaultDockerConfigFilePath
	}
	return ""
}

func (c *config) getOutputConfigPath() string {
	if c.dryRun {
		return engine.SaveToSTDOUT
	}
	if c.dropInConfigPath != "" {
		return c.dropInConfigPath
	}
	return c.resolveConfigFilePath()
}

func (c *config) useDropIn() bool {
	return c.dropInConfigPath != ""
}

func ConfigureRuntime(c config) error {
	if err := c.validate(); err != nil {
		return err
	}

	configFilePath := c.resolveConfigFilePath()
	if !c.dryRun && !c.skipConfigBackup {
		backups, err := backupRuntimeConfigFiles(c)
		if err != nil {
			return fmt.Errorf("backup runtime config: %w", err)
		}
		for _, path := range backups {
			log.Printf("Backed up runtime config to %v\n", path)
		}
	}

	lg := logger.New()
	var cfg engine.Interface
	var err error
	switch c.runtime {
	case "containerd":
		cfg, err = containerd.New(
			containerd.WithLogger(lg),
			containerd.WithPath(configFilePath),
			containerd.WithContainerAnnotations(engine.DefaultCDIAnnotationPattern),
			containerd.WithPodAnnotations(engine.DefaultCDIAnnotationPattern),
			containerd.WithDropIn(c.useDropIn()),
		)
	case "crio":
		cfg, err = crio.New(
			crio.WithLogger(lg),
			crio.WithPath(configFilePath),
			crio.WithDropIn(c.useDropIn()),
		)
	case "docker":
		cfg, err = docker.New(
			docker.WithLogger(lg),
			docker.WithPath(configFilePath),
		)
	default:
		err = fmt.Errorf("unrecognized runtime '%v'", c.runtime)
	}
	if err != nil || cfg == nil {
		return fmt.Errorf("unable to load config for runtime %v: %v", c.runtime, err)
	}

	if c.cdiEnabled {
		switch c.runtime {
		case "containerd", "docker":
			cfg.EnableCDI()
		default:
			log.Printf("Ignoring cdi.enabled flag for %v", c.runtime)
		}
	}

	err = cfg.AddRuntime(
		engine.IluvatarRutimeName,
		c.path,
		c.setAsDefault,
	)
	if err != nil {
		return fmt.Errorf("unable to update config: %v", err)
	}

	outputPath := c.getOutputConfigPath()
	if _, ok := cfg.(*containerd.ConfigV1); ok && c.useDropIn() && !c.dryRun {
		outputPath = configFilePath
	}

	n, err := cfg.Save(outputPath)
	if err != nil {
		return fmt.Errorf("unable to flush config: %v", err)
	}

	if outputPath != engine.SaveToSTDOUT {
		if n == 0 {
			log.Printf("Removed empty config from %v\n", outputPath)
		} else {
			log.Printf("Wrote updated config to %v\n", outputPath)
		}
		log.Printf("It is recommended that %v daemon be restarted.\n", c.runtime)
	}

	return nil
}

func backupRuntimeConfigFiles(c config) ([]string, error) {
	return engine.BackupExistingFiles(c.resolveConfigFilePath())
}
