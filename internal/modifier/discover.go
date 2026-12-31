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

package modifier

import (
	"fmt"

	"github.com/opencontainers/runtime-spec/specs-go"

	"gitee.com/deep-spark/ix-container-runtime/internal/discover"
	"gitee.com/deep-spark/ix-container-runtime/internal/edits"
	"gitee.com/deep-spark/ix-container-runtime/internal/logger"
	"gitee.com/deep-spark/ix-container-runtime/internal/oci"
)

type discoverModifier struct {
	logger     logger.Interface
	discoverer discover.Discover
}

func newModifierFromDiscoverer(log logger.Interface, d discover.Discover) oci.SpecModifier {
	return discoverModifier{
		logger:     log,
		discoverer: d,
	}
}

func (m discoverModifier) Modify(spec *specs.Spec) error {
	specEdits, err := edits.FromDiscoverer(m.discoverer)
	if err != nil {
		return fmt.Errorf("failed to get required container edits: %v", err)
	}
	if specEdits == nil {
		return nil
	}
	return specEdits.Apply(spec)
}
