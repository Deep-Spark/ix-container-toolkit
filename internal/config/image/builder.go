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

package image

import (
	"fmt"
	"strings"

	"gitee.com/deep-spark/ix-container-runtime/internal/config"
	"github.com/opencontainers/runtime-spec/specs-go"
)

type builder struct {
	env                            map[string]string
	mounts                         []specs.Mount
	annotations                    map[string]string
	annotationPrefixes             []string
	Cfg                            *config.Config
	isPrivileged                   bool
	acceptDeviceListAsVolumeMounts bool
	acceptEnvvarUnprivileged       bool
}

// New creates a new CUDA image from the input options.
func New(opt ...Option) (CUDA, error) {
	b := &builder{
		acceptEnvvarUnprivileged: true,
	}
	for _, o := range opt {
		if err := o(b); err != nil {
			return CUDA{}, err
		}
	}
	if b.env == nil {
		b.env = make(map[string]string)
	}

	return b.build()
}

// build creates a CUDA image from the builder.
func (b builder) build() (CUDA, error) {
	c := CUDA{
		env:                            b.env,
		mounts:                         b.mounts,
		annotations:                    b.annotations,
		annotationPrefixes:             b.annotationPrefixes,
		Cfg:                            b.Cfg,
		isPrivileged:                   b.isPrivileged,
		acceptDeviceListAsVolumeMounts: b.acceptDeviceListAsVolumeMounts,
		acceptEnvvarUnprivileged:       b.acceptEnvvarUnprivileged,
	}
	return c, nil
}

type Option func(*builder) error

// WithEnv sets the environment variables to use when creating the CUDA image.
// Note that this also overwrites the values set with WithEnvMap.
func WithEnv(env []string) Option {
	return func(b *builder) error {
		envmap := make(map[string]string)
		for _, e := range env {
			parts := strings.SplitN(e, "=", 2)
			if len(parts) != 2 {
				return fmt.Errorf("invalid environment variable: %v", e)
			}
			envmap[parts[0]] = parts[1]
		}
		return WithEnvMap(envmap)(b)
	}
}

// WithEnvMap sets the environment variable map to use when creating the CUDA image.
// Note that this also overwrites the values set with WithEnv.
func WithEnvMap(env map[string]string) Option {
	return func(b *builder) error {
		b.env = env
		return nil
	}
}

// WithMounts sets the mounts associated with the CUDA image.
func WithMounts(mounts []specs.Mount) Option {
	return func(b *builder) error {
		b.mounts = mounts
		return nil
	}
}
func WithConfig(cfg *config.Config) Option {
	return func(b *builder) error {
		b.Cfg = cfg
		return nil
	}
}

func WithAnnotations(annotations map[string]string) Option {
	return func(b *builder) error {
		b.annotations = annotations
		return nil
	}
}

func WithAnnotationsPrefixes(prefixes []string) Option {
	return func(b *builder) error {
		b.annotationPrefixes = prefixes
		return nil
	}
}

func WithPrivileged(isPrivileged bool) Option {
	return func(b *builder) error {
		b.isPrivileged = isPrivileged
		return nil
	}
}

func WithAcceptDeviceListAsVolumeMounts(acceptDeviceListAsVolumeMounts bool) Option {
	return func(b *builder) error {
		b.acceptDeviceListAsVolumeMounts = acceptDeviceListAsVolumeMounts
		return nil
	}
}

func WithAcceptEnvvarUnprivileged(acceptEnvvarUnprivileged bool) Option {
	return func(b *builder) error {
		b.acceptEnvvarUnprivileged = acceptEnvvarUnprivileged
		return nil
	}
}
