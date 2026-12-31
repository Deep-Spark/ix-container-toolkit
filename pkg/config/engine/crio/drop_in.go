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

import "gitee.com/deep-spark/ix-container-runtime/pkg/config/engine"

// dropInConfig reads runtime options from the merged crio.conf / crio.conf.d
// configuration and writes only the Iluvatar snippet to a drop-in file.
type dropInConfig struct {
	source *Config
	dest   *Config
}

var _ engine.Interface = (*dropInConfig)(nil)

func (d *dropInConfig) DefaultRuntime() string {
	return d.source.DefaultRuntime()
}

func (d *dropInConfig) AddRuntime(name string, path string, setAsDefault bool, overrides ...map[string]interface{}) error {
	_ = overrides
	return d.dest.addRuntimeFrom(d.source, name, path, setAsDefault)
}

func (d *dropInConfig) Set(key string, value interface{}) {
	d.dest.Set(key, value)
}

func (d *dropInConfig) RemoveRuntime(name string) error {
	return d.dest.RemoveRuntime(name)
}

func (d *dropInConfig) Save(path string) (int64, error) {
	return d.dest.Save(path)
}

func (d *dropInConfig) EnableCDI() {
	d.dest.EnableCDI()
}
