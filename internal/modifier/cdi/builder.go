/**
# Copyright (c) 2026, Shanghai Iluvatar CoreX Semiconductor Co., Ltd.
**/

package cdi

import (
	"fmt"

	"tags.cncf.io/container-device-interface/pkg/cdi"
	"tags.cncf.io/container-device-interface/specs-go"

	"gitee.com/deep-spark/ix-container-runtime/internal/logger"
	"gitee.com/deep-spark/ix-container-runtime/internal/oci"
)

type builder struct {
	logger   logger.Interface
	specDirs []string
	devices  []string
	cdiSpec  *specs.Spec
}

type Option func(*builder)

func New(opts ...Option) (oci.SpecModifier, error) {
	b := &builder{}
	for _, opt := range opts {
		opt(b)
	}
	if b.logger == nil {
		b.logger = logger.New()
	}
	return b.build()
}

func (m builder) build() (oci.SpecModifier, error) {
	if len(m.devices) == 0 && m.cdiSpec == nil {
		return nil, nil
	}

	if m.cdiSpec != nil {
		return fromCDISpec{cdiSpec: &cdi.Spec{Spec: m.cdiSpec}}, nil
	}

	registry, err := cdi.NewCache(
		cdi.WithAutoRefresh(false),
		cdi.WithSpecDirs(m.specDirs...),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create CDI registry: %v", err)
	}

	return fromRegistry{
		logger:   m.logger,
		registry: registry,
		devices:  m.devices,
	}, nil
}

func WithLogger(log logger.Interface) Option {
	return func(b *builder) {
		b.logger = log
	}
}

func WithSpecDirs(specDirs ...string) Option {
	return func(b *builder) {
		b.specDirs = specDirs
	}
}

func WithDevices(devices ...string) Option {
	return func(b *builder) {
		b.devices = devices
	}
}

func WithSpec(spec *specs.Spec) Option {
	return func(b *builder) {
		b.cdiSpec = spec
	}
}
