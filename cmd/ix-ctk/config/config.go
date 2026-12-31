/**
# Copyright (c) 2026, Shanghai Iluvatar CoreX Semiconductor Co., Ltd.
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
# http://www.apache.org/licenses/LICENSE-2.0
**/

package config

import (
	"github.com/urfave/cli/v2"

	createdefault "gitee.com/deep-spark/ix-container-runtime/cmd/ix-ctk/config/create-default"
)

type command struct{}

// NewCommand constructs a config command.
func NewCommand() *cli.Command {
	c := command{}
	return c.build()
}

func (m command) build() *cli.Command {
	return &cli.Command{
		Name:  "config",
		Usage: "Interact with the IX Container Toolkit configuration",
		Subcommands: []*cli.Command{
			createdefault.NewCommand(),
		},
	}
}
