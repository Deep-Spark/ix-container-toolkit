/**
# Copyright (c) 2026, Shanghai Iluvatar CoreX Semiconductor Co., Ltd.
**/

package root

import (
	"fmt"
	"io"
	"os"

	"gitee.com/deep-spark/ix-container-runtime/pkg/ixcdi/spec"
	transformroot "gitee.com/deep-spark/ix-container-runtime/pkg/ixcdi/transform/root"
	"github.com/urfave/cli/v2"
	"tags.cncf.io/container-device-interface/pkg/cdi"
)

type transformOptions struct {
	input  string
	output string
}

type options struct {
	transformOptions
	from       string
	to         string
	relativeTo string
}

func NewCommand() *cli.Command {
	opts := options{}

	c := cli.Command{
		Name:  "root",
		Usage: "Apply a root transform to a CDI specification",
		Before: func(c *cli.Context) error {
			return validateFlags(&opts)
		},
		Action: func(c *cli.Context) error {
			return run(&opts)
		},
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:        "from",
				Usage:       "specify the root to be transformed",
				Destination: &opts.from,
			},
			&cli.StringFlag{
				Name:        "input",
				Usage:       "Specify the file to read the CDI specification from. If this is '-' the specification is read from STDIN",
				Value:       "-",
				Destination: &opts.input,
			},
			&cli.StringFlag{
				Name:        "output",
				Usage:       "Specify the file to output the generated CDI specification to. If this is '' the specification is output to STDOUT",
				Destination: &opts.output,
			},
			&cli.StringFlag{
				Name:        "relative-to",
				Usage:       "specify whether the transform is relative to the host or to the container. One of [ host | container ]",
				Value:       "host",
				Destination: &opts.relativeTo,
			},
			&cli.StringFlag{
				Name:        "to",
				Usage:       "specify the replacement root. If this is the same as the from root, the transform is a no-op.",
				Destination: &opts.to,
			},
		},
	}
	return &c
}

func validateFlags(opts *options) error {
	switch opts.relativeTo {
	case "host", "container":
		return nil
	default:
		return fmt.Errorf("invalid --relative-to value: %v", opts.relativeTo)
	}
}

func run(opts *options) error {
	s, err := opts.Load()
	if err != nil {
		return fmt.Errorf("failed to load CDI specification: %w", err)
	}

	err = transformroot.New(
		transformroot.WithRoot(opts.from),
		transformroot.WithTargetRoot(opts.to),
		transformroot.WithRelativeTo(opts.relativeTo),
	).Transform(s.Raw())
	if err != nil {
		return fmt.Errorf("failed to transform CDI specification: %w", err)
	}

	return opts.Save(s)
}

func (o transformOptions) Load() (spec.Interface, error) {
	contents, err := o.getContents()
	if err != nil {
		return nil, fmt.Errorf("failed to read spec contents: %v", err)
	}

	raw, err := cdi.ParseSpec(contents)
	if err != nil {
		return nil, fmt.Errorf("failed to parse CDI spec: %v", err)
	}

	return spec.New(spec.WithRawSpec(raw))
}

func (o transformOptions) getContents() ([]byte, error) {
	if o.input == "-" {
		return io.ReadAll(os.Stdin)
	}
	return os.ReadFile(o.input)
}

func (o transformOptions) Save(s spec.Interface) error {
	if o.output == "" {
		_, err := s.WriteTo(os.Stdout)
		if err != nil {
			return fmt.Errorf("failed to write CDI spec to STDOUT: %v", err)
		}
		return nil
	}
	return s.Save(o.output)
}
