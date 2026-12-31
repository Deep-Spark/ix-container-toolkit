/**
# Copyright (c) 2026, Shanghai Iluvatar CoreX Semiconductor Co., Ltd.
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
# http://www.apache.org/licenses/LICENSE-2.0
**/

package createdefault

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/urfave/cli/v2"

	config "gitee.com/deep-spark/ix-container-runtime/api/config/v1"
)

type command struct{}

type options struct {
	Output string
}

// NewCommand constructs a create-default config command.
func NewCommand() *cli.Command {
	c := command{}
	return c.build()
}

func (m command) build() *cli.Command {
	opts := options{}

	return &cli.Command{
		Name:    "default",
		Aliases: []string{"create-default", "generate-default"},
		Usage:   "Generate the default IX Container Toolkit configuration file",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:        "output",
				Aliases:     []string{"o"},
				Usage:       "Specify the output file to write to; If not specified, the output is written to stdout",
				Destination: &opts.Output,
			},
		},
		Action: func(c *cli.Context) error {
			return m.run(&opts)
		},
	}
}

func (m command) run(opts *options) error {
	cfgToml, err := config.New()
	if err != nil {
		return fmt.Errorf("failed to create default config: %v", err)
	}

	output, err := createOutput(opts.Output)
	if err != nil {
		return fmt.Errorf("failed to open output file: %v", err)
	}
	defer output.Close()

	if _, err := cfgToml.Save(output); err != nil {
		return fmt.Errorf("failed to save config: %v", err)
	}
	return nil
}

func createOutput(path string) (io.WriteCloser, error) {
	if path == "" {
		return nopCloser{os.Stdout}, nil
	}
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
	}
	return os.Create(path)
}

type nopCloser struct {
	io.Writer
}

func (nopCloser) Close() error { return nil }
