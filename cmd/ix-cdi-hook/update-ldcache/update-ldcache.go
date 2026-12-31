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

package ldcache

import (
	"errors"
	"fmt"
	"log"
	"os"

	"gitee.com/deep-spark/ix-container-runtime/internal/ldconfig"
	"gitee.com/deep-spark/ix-container-runtime/internal/oci"
	"github.com/moby/sys/reexec"
	"github.com/urfave/cli/v2"
)

const reexecUpdateLdCacheCommandName = "reexec-update-ldcache"

type options struct {
	folders       cli.StringSlice
	ldconfigPath  string
	containerSpec string
}

func init() {
	reexec.Register(reexecUpdateLdCacheCommandName, updateLdCacheHandler)
	if reexec.Init() {
		os.Exit(0)
	}
}

// NewCommand constructs an update-ldcache command.
func NewCommand() *cli.Command {
	cfg := &options{}

	return &cli.Command{
		Name:  "update-ldcache",
		Usage: "Update ldcache in a container by running ldconfig",
		Before: func(_ *cli.Context) error {
			if cfg.ldconfigPath == "" {
				return errors.New("ldconfig-path must be specified")
			}
			return nil
		},
		Action: func(_ *cli.Context) error {
			return run(cfg)
		},
		Flags: []cli.Flag{
			&cli.StringSliceFlag{
				Name:        "folder",
				Usage:       "Specify a folder to add to /etc/ld.so.conf before updating the ld cache",
				Destination: &cfg.folders,
			},
			&cli.StringFlag{
				Name:        "ldconfig-path",
				Usage:       "Specify the path to the host ldconfig program",
				Destination: &cfg.ldconfigPath,
				Value:       "/sbin/ldconfig",
			},
			&cli.StringFlag{
				Name:        "container-spec",
				Usage:       "Path to the OCI container state; empty or '-' reads from STDIN",
				Destination: &cfg.containerSpec,
			},
		},
	}
}

func run(cfg *options) error {
	s, err := oci.LoadContainerState(cfg.containerSpec)
	if err != nil {
		return fmt.Errorf("failed to load container state: %w", err)
	}

	containerRootDir, err := s.GetContainerRoot()
	if err != nil {
		return fmt.Errorf("failed to determine container root: %w", err)
	}
	if containerRootDir == "" || containerRootDir == "/" {
		return fmt.Errorf("failed to determine container root: %q", containerRootDir)
	}

	runner, err := ldconfig.NewRunner(
		reexecUpdateLdCacheCommandName,
		cfg.ldconfigPath,
		containerRootDir,
		cfg.folders.Value()...,
	)
	if err != nil {
		return err
	}
	return runner.Run()
}

func updateLdCacheHandler() {
	if err := updateLdCache(os.Args); err != nil {
		log.Fatalf("Error updating ldcache: %v", err)
	}
}

func updateLdCache(args []string) error {
	updater, err := ldconfig.NewFromArgs(args...)
	if err != nil {
		return fmt.Errorf("failed to construct ldconfig runner: %w", err)
	}
	return updater.UpdateLDCache()
}
