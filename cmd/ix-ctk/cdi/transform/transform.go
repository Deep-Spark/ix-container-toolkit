/**
# Copyright (c) 2026, Shanghai Iluvatar CoreX Semiconductor Co., Ltd.
**/

package transform

import (
	"gitee.com/deep-spark/ix-container-runtime/cmd/ix-ctk/cdi/transform/root"
	"gitee.com/deep-spark/ix-container-runtime/internal/logger"
	"github.com/urfave/cli/v2"
)

type command struct {
	logger logger.Interface
}

func NewCommand() *cli.Command {
	c := command{logger: logger.New()}
	return c.build()
}

func (m command) build() *cli.Command {
	return &cli.Command{
		Name:  "transform",
		Usage: "Apply a transform to a CDI specification",
		Subcommands: []*cli.Command{
			root.NewCommand(),
		},
	}
}
