/**
# Copyright (c) 2026, Shanghai Iluvatar CoreX Semiconductor Co., Ltd.
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
# http://www.apache.org/licenses/LICENSE-2.0
**/

package symlinks

import (
	"fmt"
	"path/filepath"
	"strings"

	"gitee.com/deep-spark/ix-container-runtime/internal/oci"
	log "github.com/sirupsen/logrus"
	"github.com/urfave/cli/v2"
)

type options struct {
	links         cli.StringSlice
	containerSpec string
}

// NewCommand constructs the create-symlinks hook command.
func NewCommand() *cli.Command {
	cfg := &options{}
	return &cli.Command{
		Name:  "create-symlinks",
		Usage: "Create symbolic links in a container root filesystem",
		Action: func(_ *cli.Context) error {
			return run(cfg)
		},
		Flags: []cli.Flag{
			&cli.StringSliceFlag{
				Name:        "link",
				Usage:       "Link to create, specified as target::link",
				Destination: &cfg.links,
			},
			&cli.StringFlag{
				Name:        "container-spec",
				Usage:       "Path to the OCI container state; empty or '-' reads from STDIN",
				Destination: &cfg.containerSpec,
				Hidden:      true,
			},
		},
	}
}

func run(cfg *options) error {
	log.Infof("start to create symlinks")
	state, err := oci.LoadContainerState(cfg.containerSpec)
	if err != nil {
		return fmt.Errorf("failed to load container state: %w", err)
	}

	containerRoot, err := state.GetContainerRoot()
	if err != nil {
		return fmt.Errorf("failed to determine container root: %w", err)
	}
	if containerRoot == "" || filepath.Clean(containerRoot) == "/" {
		return fmt.Errorf("failed to determine container root: %q", containerRoot)
	}

	created := make(map[string]struct{})
	for _, specification := range cfg.links.Value() {
		if _, exists := created[specification]; exists {
			log.Debugf("link %q already processed", specification)
			continue
		}
		parts := strings.Split(specification, "::")
		if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
			return fmt.Errorf("invalid symlink specification %q", specification)
		}
		if err := createSymlinkInRoot(containerRoot, parts[0], parts[1]); err != nil {
			return fmt.Errorf("failed to create link %q: %w", specification, err)
		}
		created[specification] = struct{}{}
	}
	return nil
}
