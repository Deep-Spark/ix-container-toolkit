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

package main

import (
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/sirupsen/logrus"
	"github.com/urfave/cli/v2"
	"golang.org/x/sys/unix"

	"gitee.com/deep-spark/ix-container-runtime/cmd/ix-ctk-installer/container/runtime"
	"gitee.com/deep-spark/ix-container-runtime/cmd/ix-ctk-installer/toolkit"
)

const (
	toolkitPidFilename       = "toolkit.pid"
	defaultPidFile           = "/run/iluvatar/toolkit/" + toolkitPidFilename
	defaultToolkitInstallDir = "/usr/local/iluvatar"
	toolkitSubDir            = "toolkit"
	defaultRuntime           = "docker"
	defaultSourceRoot        = "/artifacts"
)

var (
	waitingForSignal = make(chan bool, 1)
	signalReceived   = make(chan bool, 1)
)

type options struct {
	toolkitInstallDir string
	noDaemon          bool
	pidFile           string
	sourceRoot        string
	noRuntimeConfig   bool
	runtime           string
	debug             bool

	toolkitOptions toolkit.Options
	runtimeOptions runtime.Options
}

func (o options) toolkitRoot() string {
	return filepath.Join(o.toolkitInstallDir, toolkitSubDir)
}

func main() {
	logger := logrus.New()
	app := newApp(logger)
	logger.Infof("Starting %v", app.Name)
	if err := app.Run(os.Args); err != nil {
		logger.Errorf("error running %v: %v", app.Name, err)
		os.Exit(1)
	}
	logger.Infof("Completed %v", app.Name)
}

func newApp(logger *logrus.Logger) *cli.App {
	opts := &options{}
	installer := &toolkit.Installer{}

	app := &cli.App{
		Name:  "ix-ctk-installer",
		Usage: "Install the IX Container Toolkit and configure the specified runtime to use the `iluvatar` runtime.",
		Before: func(c *cli.Context) error {
			if opts.debug {
				logger.SetLevel(logrus.DebugLevel)
			}
			if opts.sourceRoot == "" {
				opts.sourceRoot = defaultSourceRoot
			}
			logInstallerFlags(logger, c)
			*installer = *toolkit.NewInstaller(
				toolkit.WithLogger(logger),
				toolkit.WithSourceRoot(opts.sourceRoot),
				toolkit.WithToolkitRoot(opts.toolkitRoot()),
			)
			return validate(c, logger, installer, opts)
		},
		Action: func(c *cli.Context) error {
			return run(c, logger, installer, opts)
		},
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:        "no-daemon",
				Aliases:     []string{"n"},
				Usage:       "terminate immediately after setting up the runtime. No cleanup will be performed",
				Destination: &opts.noDaemon,
				EnvVars:     []string{"NO_DAEMON"},
			},
			&cli.BoolFlag{
				Name: "no-runtime-config",
				Usage: "Disables configuration of a container runtime. Use this when the runtime is already " +
					"configured and the installer only deploys toolkit binaries.",
				Destination: &opts.noRuntimeConfig,
				EnvVars:     []string{"NO_RUNTIME_CONFIG"},
			},
			&cli.StringFlag{
				Name:        "runtime",
				Aliases:     []string{"r"},
				Usage:       "the runtime to setup on this node. One of {'docker', 'crio', 'containerd'}",
				Value:       defaultRuntime,
				Destination: &opts.runtime,
				EnvVars:     []string{"RUNTIME"},
			},
			&cli.StringFlag{
				Name:    "toolkit-install-dir",
				Aliases: []string{"root"},
				Usage: "Directory where the IX Container Toolkit is installed. Components are placed in `ROOT`/toolkit. " +
					"In a containerized installer this is the path in the container and should match the host path.",
				Value:       defaultToolkitInstallDir,
				Destination: &opts.toolkitInstallDir,
				EnvVars:     []string{"TOOLKIT_INSTALL_DIR", "ROOT"},
			},
			&cli.StringFlag{
				Name:        "toolkit-source-root",
				Usage:       "Folder where the toolkit binaries can be found (default /artifacts)",
				Destination: &opts.sourceRoot,
				EnvVars:     []string{"TOOLKIT_SOURCE_ROOT"},
			},
			&cli.StringFlag{
				Name:        "pid-file",
				Value:       defaultPidFile,
				Usage:       "path to a toolkit.pid file so only a single installer instance runs",
				Destination: &opts.pidFile,
				EnvVars:     []string{"TOOLKIT_PID_FILE", "PID_FILE"},
			},
			&cli.BoolFlag{
				Name:        "debug",
				Usage:       "enable debug-level log in the toolkit installer",
				Destination: &opts.debug,
				EnvVars:     []string{"TOOLKIT_DEBUG"},
			},
		},
	}

	app.Flags = append(app.Flags, toolkit.Flags(&opts.toolkitOptions)...)
	app.Flags = append(app.Flags, runtime.Flags(&opts.runtimeOptions)...)
	return app
}

func logInstallerFlags(logger *logrus.Logger, c *cli.Context) {
	if logger == nil || c == nil || c.App == nil {
		return
	}
	logger.Infof("ix-ctk-installer flags:")
	seen := make(map[string]bool)
	for _, f := range c.App.Flags {
		names := f.Names()
		if len(names) == 0 {
			continue
		}
		name := names[0]
		if seen[name] {
			continue
		}
		seen[name] = true
		logger.Infof("  --%s=%v", name, c.Value(name))
	}
}

func validate(c *cli.Context, logger *logrus.Logger, installer *toolkit.Installer, o *options) error {
	if o.toolkitInstallDir == "" {
		return fmt.Errorf("the install root must be specified")
	}
	if filepath.Base(o.pidFile) != toolkitPidFilename {
		return fmt.Errorf("invalid toolkit.pid path %v", o.pidFile)
	}
	o.toolkitOptions.SetCreateDeviceNodes(c.StringSlice("create-device-nodes"))
	if err := installer.ValidateOptions(&o.toolkitOptions); err != nil {
		return err
	}
	return o.runtimeOptions.Validate(logger, c, o.runtime, o.toolkitRoot(), o.toolkitOptions.CDIEnabled)
}

func run(c *cli.Context, logger *logrus.Logger, installer *toolkit.Installer, o *options) error {
	if err := initialize(logger, o.pidFile); err != nil {
		return fmt.Errorf("unable to initialize: %v", err)
	}
	defer shutdown(logger, o.pidFile)

	if len(o.toolkitOptions.ContainerRuntimeRuntimes) == 0 {
		o.toolkitOptions.ContainerRuntimeRuntimes = []string{"runc", "crun", "docker-runc"}
	}

	if err := installer.Install(c, &o.toolkitOptions); err != nil {
		return fmt.Errorf("unable to install toolkit: %v", err)
	}

	configurer := runtime.NewConfigurer(o.runtime, o.noRuntimeConfig)
	if err := configurer.Setup(c, &o.runtimeOptions); err != nil {
		return fmt.Errorf("unable to setup runtime: %w", err)
	}

	if o.noDaemon {
		return nil
	}

	if err := waitForSignal(logger); err != nil {
		return fmt.Errorf("unable to wait for signal: %v", err)
	}

	if err := configurer.Cleanup(c, &o.runtimeOptions); err != nil {
		return fmt.Errorf("unable to cleanup runtime: %v", err)
	}
	return nil
}

func initialize(logger *logrus.Logger, pidFile string) error {
	logger.Infof("Initializing")
	if dir := filepath.Dir(pidFile); dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("unable to create folder for pidfile: %w", err)
		}
	}

	f, err := os.Create(pidFile)
	if err != nil {
		return fmt.Errorf("unable to create pidfile: %v", err)
	}

	if err := unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		logger.Warningf("Unable to get exclusive lock on '%v'", pidFile)
		logger.Warningf("This normally means an instance of the IX toolkit container is already running, aborting")
		return fmt.Errorf("unable to get flock on pidfile: %v", err)
	}

	if _, err := fmt.Fprintf(f, "%v\n", os.Getpid()); err != nil {
		return fmt.Errorf("unable to write PID to pidfile: %v", err)
	}

	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGHUP, syscall.SIGINT, syscall.SIGQUIT, syscall.SIGPIPE, syscall.SIGTERM)
	go func() {
		<-sigs
		select {
		case <-waitingForSignal:
			signalReceived <- true
		default:
			logger.Infof("Signal received, exiting early")
			shutdown(logger, pidFile)
			os.Exit(0)
		}
	}()
	return nil
}

func waitForSignal(logger *logrus.Logger) error {
	logger.Infof("Waiting for signal")
	waitingForSignal <- true
	<-signalReceived
	return nil
}

func shutdown(logger *logrus.Logger, pidFile string) {
	logger.Infof("Shutting Down")
	if err := os.Remove(pidFile); err != nil {
		logger.Warningf("Unable to remove pidfile: %v", err)
	}
}
