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

package crio

import (
	"fmt"

	"gitee.com/deep-spark/ix-container-runtime/internal/logger"
	"gitee.com/deep-spark/ix-container-runtime/pkg/config/engine"
	"github.com/pelletier/go-toml"
)

type builder struct {
	logger logger.Interface
	path   string
	dropIn bool
}

// Option defines a function that can be used to configure the config builder
type Option func(*builder)

// WithLogger sets the logger for the config builder
func WithLogger(log logger.Interface) Option {
	return func(b *builder) {
		b.logger = log
	}
}

// WithPath sets the path for the config builder
func WithPath(path string) Option {
	return func(b *builder) {
		b.path = path
	}
}

// WithDropIn writes runtime settings to a drop-in file instead of the
// top-level crio.conf.
func WithDropIn(dropIn bool) Option {
	return func(b *builder) {
		b.dropIn = dropIn
	}
}

func (b *builder) build() (engine.Interface, error) {
	if b.path == "" {
		return nil, fmt.Errorf("config path is empty")
	}

	config, err := b.loadMergedConfig(b.path)
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %v", err)
	}

	if !b.dropIn {
		return config, nil
	}

	empty, err := toml.TreeFromMap(map[string]interface{}{})
	if err != nil {
		empty, _ = toml.Load("")
	}
	return &dropInConfig{
		source: config,
		dest:   &Config{Tree: empty},
	}, nil
}
