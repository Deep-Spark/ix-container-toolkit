/**
# Copyright (c) 2026, Shanghai Iluvatar CoreX Semiconductor Co., Ltd.
# SPDX-License-Identifier: Apache-2.0
**/

package discover

var _ Discover = (*EnvVar)(nil)

func (e EnvVar) Devices() ([]Device, error) { return nil, nil }
func (e EnvVar) EnvVars() ([]EnvVar, error) { return []EnvVar{e}, nil }
func (e EnvVar) Mounts() ([]Mount, error)   { return nil, nil }
func (e EnvVar) Hooks() ([]Hook, error)     { return nil, nil }
