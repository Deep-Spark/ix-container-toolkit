/**
# Copyright (c) 2026, Shanghai Iluvatar CoreX Semiconductor Co., Ltd.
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

package commands

import (
	"strings"

	symlinks "gitee.com/deep-spark/ix-container-runtime/cmd/ix-cdi-hook/create-symlinks"
	"gitee.com/deep-spark/ix-container-runtime/cmd/ix-cdi-hook/cudacompat"
	ldcache "gitee.com/deep-spark/ix-container-runtime/cmd/ix-cdi-hook/update-ldcache"
	log "github.com/sirupsen/logrus"
	"github.com/urfave/cli/v2"
)

// ConfigureCDIHookCommand configures a base command with supported CDI hooks
// and error handling for unsupported hooks.
// This allows the same command to be used for the ix-cdi-hook and
// ix-ctk hook commands.
func ConfigureCDIHookCommand(base *cli.Command) *cli.Command {
	// Unsupported hooks warn and exit successfully so containers still launch
	// when a CDI spec refers to a hook not present in this toolkit version.
	base.Action = func(c *cli.Context) error {
		return issueUnsupportedHookWarning(c)
	}
	base.OnUsageError = func(c *cli.Context, err error, _ bool) error {
		if !strings.HasPrefix(err.Error(), "flag provided but not defined: -") {
			return err
		}
		if name := firstNonFlagArg(c.Args().Slice()); name != "" {
			for _, sc := range base.Subcommands {
				if sc.HasName(name) {
					return err
				}
			}
		}
		return issueUnsupportedHookWarning(c)
	}

	base.Subcommands = []*cli.Command{
		symlinks.NewCommand(),
		cudacompat.NewCommand(),
		ldcache.NewCommand(),
		{
			Name:   "noop",
			Usage:  "The noop hook performs no actions and is only added to facilitate basic testing of the CLI",
			Hidden: true,
			Action: func(_ *cli.Context) error { return nil },
		},
	}
	return base
}

// NewApp constructs a top-level App for the dedicated ix-cdi-hook binary.
func NewApp() *cli.App {
	var debug, quiet bool

	cmd := ConfigureCDIHookCommand(&cli.Command{
		Name:  "ix-cdi-hook",
		Usage: "Command to structure files for usage inside a container, called as hooks from a container runtime",
	})

	app := &cli.App{
		Name:            cmd.Name,
		Usage:           cmd.Usage,
		Action:          cmd.Action,
		Commands:        cmd.Subcommands,
		OnUsageError:    cmd.OnUsageError,
		HideHelpCommand: true,
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:        "debug",
				Aliases:     []string{"d"},
				Usage:       "Enable debug-level logging",
				Destination: &debug,
				EnvVars:     []string{"IX_CTK_DEBUG", "IX_CDI_DEBUG"},
			},
			&cli.BoolFlag{
				Name:        "quiet",
				Usage:       "Suppress all output except for errors; overrides --debug",
				Destination: &quiet,
				EnvVars:     []string{"IX_CTK_QUIET", "IX_CDI_QUIET"},
			},
		},
		Before: func(_ *cli.Context) error {
			level := log.InfoLevel
			if debug {
				level = log.DebugLevel
			}
			if quiet {
				level = log.ErrorLevel
			}
			log.SetLevel(level)
			return nil
		},
	}
	app.CommandNotFound = func(c *cli.Context, _ string) {
		_ = issueUnsupportedHookWarning(c)
	}
	return app
}

func firstNonFlagArg(args []string) string {
	for _, arg := range args {
		if !strings.HasPrefix(arg, "-") {
			return arg
		}
	}
	return ""
}

func issueUnsupportedHookWarning(c *cli.Context) error {
	args := c.Args().Slice()
	if len(args) == 0 {
		log.Warningf("No CDI hook specified")
	} else {
		log.Warningf("Unsupported CDI hook: %v", args[0])
	}
	return nil
}
