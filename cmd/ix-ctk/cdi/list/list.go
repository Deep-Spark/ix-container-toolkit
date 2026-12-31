/**
# Copyright (c) 2026, Shanghai Iluvatar CoreX Semiconductor Co., Ltd.
**/

package list

import (
	"errors"
	"fmt"

	"gitee.com/deep-spark/ix-container-runtime/internal/logger"
	"github.com/urfave/cli/v2"
	"tags.cncf.io/container-device-interface/pkg/cdi"
)

type command struct {
	logger logger.Interface
}

type config struct {
	cdiSpecDirs cli.StringSlice
}

func NewCommand() *cli.Command {
	c := command{logger: logger.New()}
	return c.build()
}

func (m command) build() *cli.Command {
	cfg := config{}

	c := cli.Command{
		Name:  "list",
		Usage: "List the available CDI devices",
		Action: func(c *cli.Context) error {
			dirs := cfg.cdiSpecDirs.Value()
			if len(dirs) == 0 {
				dirs = cdi.DefaultSpecDirs
			}
			return m.run(dirs)
		},
		Flags: []cli.Flag{
			&cli.StringSliceFlag{
				Name:        "spec-dir",
				Usage:       "specify the directories to scan for CDI specifications",
				Value:       cli.NewStringSlice(cdi.DefaultSpecDirs...),
				Destination: &cfg.cdiSpecDirs,
				EnvVars:     []string{"IX_CTK_CDI_SPEC_DIRS"},
			},
		},
	}
	return &c
}

func (m command) run(specDirs []string) error {
	if len(specDirs) == 0 {
		return errors.New("at least one CDI specification directory must be specified")
	}

	registry, err := cdi.NewCache(
		cdi.WithAutoRefresh(false),
		cdi.WithSpecDirs(specDirs...),
	)
	if err != nil {
		return fmt.Errorf("failed to create CDI cache: %v", err)
	}

	_ = registry.Refresh()
	if errs := registry.GetErrors(); len(errs) > 0 {
		m.logger.Warningf("The following registry errors were reported:")
		for k, err := range errs {
			m.logger.Warningf("%v: %v", k, err)
		}
	}

	devices := registry.ListDevices()
	m.logger.Infof("Found %d CDI devices", len(devices))
	for _, device := range devices {
		fmt.Printf("%s\n", device)
	}
	return nil
}
