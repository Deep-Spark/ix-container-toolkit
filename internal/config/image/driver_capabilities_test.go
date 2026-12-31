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
	"testing"

	"gitee.com/deep-spark/ix-container-runtime/internal/config"
)

func TestRequestedDriverCapabilitiesImexOptIn(t *testing.T) {
	img := CUDA{
		Cfg: &config.Config{
			SupportedDriverCapabilities: "utility,compute",
		},
	}
	caps, err := img.RequestedDriverCapabilities()
	if err != nil {
		t.Fatal(err)
	}
	if caps.Has(DriverCapabilityImex) {
		t.Fatal("imex must stay off when not listed in supported-driver-capabilities")
	}

	img.Cfg.SupportedDriverCapabilities = "utility,compute,imex"
	caps, err = img.RequestedDriverCapabilities()
	if err != nil {
		t.Fatal(err)
	}
	if !caps.Has(DriverCapabilityUtility) || !caps.Has(DriverCapabilityCompute) || !caps.Has(DriverCapabilityImex) {
		t.Fatalf("expected utility,compute,imex when supported includes imex, got %v", caps)
	}

	nilCfg := CUDA{}
	caps, err = nilCfg.RequestedDriverCapabilities()
	if err != nil {
		t.Fatal(err)
	}
	if !caps.Has(DriverCapabilityImex) {
		t.Fatal("imex must be on by default when config is unset")
	}
}
