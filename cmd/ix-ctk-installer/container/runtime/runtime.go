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

package runtime

import (
	"fmt"
	"path/filepath"

	"github.com/sirupsen/logrus"
	"github.com/urfave/cli/v2"

	"gitee.com/deep-spark/ix-container-runtime/cmd/ix-ctk-installer/container"
	"gitee.com/deep-spark/ix-container-runtime/internal/logger"
	"gitee.com/deep-spark/ix-container-runtime/pkg/config/engine"
	"gitee.com/deep-spark/ix-container-runtime/pkg/config/engine/containerd"
	"gitee.com/deep-spark/ix-container-runtime/pkg/config/engine/crio"
	"gitee.com/deep-spark/ix-container-runtime/pkg/config/engine/docker"
)

const (
	runtimeDocker     = "docker"
	runtimeContainerd = "containerd"
	runtimeCrio       = "crio"

	defaultSetAsDefault  = false
	defaultRuntimeName   = "iluvatar"
	defaultHostRootMount = "/host"

	runtimeSpecificDefault = "RUNTIME_SPECIFIC_DEFAULT"

	defaultContainerdConfig       = "/etc/containerd/config.toml"
	defaultContainerdDropInConfig = "/etc/containerd/conf.d/99-iluvatar.toml"
	defaultContainerdSocket       = "/run/containerd/containerd.sock"
	defaultContainerdRestartMode  = "signal"

	defaultCrioConfig       = "/etc/crio/crio.conf"
	defaultCrioDropInConfig = "/etc/crio/crio.conf.d/99-iluvatar.toml"
	defaultCrioSocket       = "/var/run/crio/crio.sock"
	defaultCrioRestartMode  = "systemd"

	defaultDockerConfig      = "/etc/docker/daemon.json"
	defaultDockerSocket      = "/var/run/docker.sock"
	defaultDockerRestartMode = "signal"
)

// Options stores runtime configuration flags for the installer.
type Options struct {
	container.Options
}

// Flags returns CLI flags for runtime setup.
func Flags(opts *Options) []cli.Flag {
	return []cli.Flag{
		&cli.StringFlag{
			Name:        "config",
			Usage:       "Path to the runtime config file",
			Value:       runtimeSpecificDefault,
			Destination: &opts.TopLevelConfigPath,
			EnvVars:     []string{"RUNTIME_CONFIG", "CONTAINERD_CONFIG", "DOCKER_CONFIG"},
		},
		&cli.StringFlag{
			Name:        "drop-in-config",
			Usage:       "Path to the Iluvatar-specific drop-in config file",
			Value:       runtimeSpecificDefault,
			Destination: &opts.DropInConfig,
			EnvVars:     []string{"RUNTIME_DROP_IN_CONFIG"},
		},
		&cli.StringFlag{
			Name: "drop-in-config-host-path",
			Usage: "When running in a container, this is the path to the drop-in config on the host. " +
				"Unused when the container path matches the host path.",
			Destination: &opts.DropInConfigHostPath,
			EnvVars:     []string{"RUNTIME_DROP_IN_CONFIG_HOST_PATH"},
		},
		&cli.StringFlag{
			Name:        "socket",
			Usage:       "Path to the runtime socket file",
			Value:       runtimeSpecificDefault,
			Destination: &opts.Socket,
			EnvVars:     []string{"RUNTIME_SOCKET", "CONTAINERD_SOCKET", "DOCKER_SOCKET"},
		},
		&cli.StringFlag{
			Name:        "restart-mode",
			Usage:       "How the runtime should be restarted: signal | systemd | none",
			Value:       runtimeSpecificDefault,
			Destination: &opts.RestartMode,
			EnvVars:     []string{"RUNTIME_RESTART_MODE"},
		},
		&cli.BoolFlag{
			Name:        "enable-cdi-in-runtime",
			Usage:       "Enable CDI in the configured runtime",
			Destination: &opts.EnableCDI,
			EnvVars:     []string{"RUNTIME_ENABLE_CDI"},
		},
		&cli.StringFlag{
			Name:        "host-root",
			Usage:       "Host root used when restarting the runtime with systemd",
			Value:       defaultHostRootMount,
			Destination: &opts.HostRootMount,
			EnvVars:     []string{"HOST_ROOT_MOUNT"},
		},
		&cli.StringFlag{
			Name:        "runtime-name",
			Aliases:     []string{"runtime-class"},
			Usage:       "Name of the Iluvatar runtime class. If set-as-default is selected, this is the default runtime.",
			Value:       defaultRuntimeName,
			Destination: &opts.RuntimeName,
			EnvVars:     []string{"IX_RUNTIME_NAME", "CONTAINERD_RUNTIME_CLASS", "DOCKER_RUNTIME_NAME"},
		},
		&cli.BoolFlag{
			Name:        "set-as-default",
			Usage:       "Set the Iluvatar runtime as the default runtime",
			Value:       defaultSetAsDefault,
			Destination: &opts.SetAsDefault,
			EnvVars:     []string{"IX_RUNTIME_SET_AS_DEFAULT", "CONTAINERD_SET_AS_DEFAULT", "DOCKER_SET_AS_DEFAULT"},
			Hidden:      true,
		},
	}
}

// Validate fills runtime-specific defaults.
func (opts *Options) Validate(log logger.Interface, c *cli.Context, runtime string, toolkitRoot string, cdiEnabled bool) error {
	switch runtime {
	case runtimeDocker, runtimeContainerd, runtimeCrio:
	default:
		return fmt.Errorf("invalid runtime %q; expected one of [containerd | crio | docker]", runtime)
	}

	opts.RuntimeDir = toolkitRoot

	if !c.IsSet("enable-cdi-in-runtime") {
		opts.EnableCDI = cdiEnabled
	}

	switch runtime {
	case runtimeDocker:
		if opts.DropInConfig != "" && opts.DropInConfig != runtimeSpecificDefault {
			log.Warningf("Ignoring drop-in-config=%q flag for docker", opts.DropInConfig)
		}
		opts.DropInConfig = ""
		if opts.TopLevelConfigPath == runtimeSpecificDefault {
			opts.TopLevelConfigPath = defaultDockerConfig
		}
		if opts.Socket == runtimeSpecificDefault {
			opts.Socket = defaultDockerSocket
		}
		if opts.RestartMode == runtimeSpecificDefault {
			opts.RestartMode = defaultDockerRestartMode
		}
	case runtimeContainerd:
		if opts.TopLevelConfigPath == runtimeSpecificDefault {
			opts.TopLevelConfigPath = defaultContainerdConfig
		}
		if opts.DropInConfig == runtimeSpecificDefault {
			opts.DropInConfig = defaultContainerdDropInConfig
		}
		if opts.Socket == runtimeSpecificDefault {
			opts.Socket = defaultContainerdSocket
		}
		if opts.RestartMode == runtimeSpecificDefault {
			opts.RestartMode = defaultContainerdRestartMode
		}
	case runtimeCrio:
		if opts.TopLevelConfigPath == runtimeSpecificDefault {
			opts.TopLevelConfigPath = defaultCrioConfig
		}
		if opts.DropInConfig == runtimeSpecificDefault {
			opts.DropInConfig = defaultCrioDropInConfig
		}
		if opts.Socket == runtimeSpecificDefault {
			opts.Socket = defaultCrioSocket
		}
		if opts.RestartMode == runtimeSpecificDefault {
			opts.RestartMode = defaultCrioRestartMode
		}
	}
	return nil
}

// Configurer installs or removes runtime configuration.
type Configurer interface {
	Cleanup(*cli.Context, *Options) error
	Setup(*cli.Context, *Options) error
}

type engineRuntime string

type noopConfigurer struct{}

// NewConfigurer returns a runtime configurer. noConfigure skips engine edits.
func NewConfigurer(name string, noConfigure bool) Configurer {
	if noConfigure {
		return &noopConfigurer{}
	}
	return engineRuntime(name)
}

func (r engineRuntime) Setup(c *cli.Context, opts *Options) error {
	logrus.Infof("Starting 'setup' for %v", r)
	cfg, err := loadEngineConfig(string(r), opts)
	if err != nil {
		return fmt.Errorf("unable to load config: %v", err)
	}
	if err := opts.Configure(cfg); err != nil {
		return fmt.Errorf("unable to configure %v: %v", r, err)
	}
	if err := restartEngine(string(r), opts); err != nil {
		return err
	}
	logrus.Infof("Completed 'setup' for %v", r)
	return nil
}

// Cleanup unconfigures the runtime (RevertConfig + remove drop-in) and restarts
// the engine. It never removes $ROOT/toolkit; host binary wipe is manual.
func (r engineRuntime) Cleanup(c *cli.Context, opts *Options) error {
	logrus.Infof("Starting 'cleanup' for %v", r)
	cfg, err := loadEngineConfig(string(r), opts)
	if err != nil {
		return fmt.Errorf("unable to load config: %v", err)
	}
	if err := opts.Unconfigure(cfg); err != nil {
		return fmt.Errorf("unable to unconfigure %v: %v", r, err)
	}
	if err := restartEngine(string(r), opts); err != nil {
		return err
	}
	logrus.Infof("Completed 'cleanup' for %v", r)
	return nil
}

func (noopConfigurer) Setup(*cli.Context, *Options) error   { return nil }
func (noopConfigurer) Cleanup(*cli.Context, *Options) error { return nil }

func loadEngineConfig(name string, opts *Options) (engine.Interface, error) {
	lg := logger.New()
	switch name {
	case runtimeDocker:
		return docker.New(
			docker.WithLogger(lg),
			docker.WithPath(opts.TopLevelConfigPath),
		)
	case runtimeContainerd:
		options := []containerd.Option{
			containerd.WithLogger(lg),
			containerd.WithPath(opts.TopLevelConfigPath),
			containerd.WithContainerAnnotations(engine.DefaultCDIAnnotationPattern),
			containerd.WithPodAnnotations(engine.DefaultCDIAnnotationPattern),
			containerd.WithDropIn(opts.DropInConfig != ""),
		}
		if opts.DropInConfigHostPath != "" && opts.DropInConfig != "" {
			options = append(options,
				containerd.WithContainerPathAsHostPath(filepath.Dir(opts.DropInConfig), filepath.Dir(opts.DropInConfigHostPath)),
			)
		}
		return containerd.New(options...)
	case runtimeCrio:
		return crio.New(
			crio.WithLogger(lg),
			crio.WithPath(opts.TopLevelConfigPath),
			crio.WithDropIn(opts.DropInConfig != ""),
		)
	default:
		return nil, fmt.Errorf("undefined runtime %v", name)
	}
}

func restartEngine(name string, opts *Options) error {
	service := name
	if name == runtimeCrio {
		service = "crio"
	}
	withSignal := container.SignalDocker
	if name == runtimeContainerd {
		withSignal = container.SignalContainerd
	}
	if err := opts.Restart(service, withSignal); err != nil {
		return fmt.Errorf("unable to restart %v: %v", name, err)
	}
	return nil
}
