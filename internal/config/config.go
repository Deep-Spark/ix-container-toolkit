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
	apiconfig "gitee.com/deep-spark/ix-container-runtime/api/config/v1"
)

// Re-export API config types and helpers for internal callers.
type (
	Config        = apiconfig.Config
	RuntimeConfig = apiconfig.RuntimeConfig
)

// LoadConfig loads the toolkit config from TOML.
// Logging is configured separately by the runtime logger (see internal/runtime).
func LoadConfig() (*Config, error) {
	return apiconfig.GetConfig()
}
