/**
# Copyright (c) 2026, Shanghai Iluvatar CoreX Semiconductor Co., Ltd.
# SPDX-License-Identifier: Apache-2.0
**/

package edits

import (
	"fmt"

	"gitee.com/deep-spark/ix-container-runtime/internal/discover"
	"tags.cncf.io/container-device-interface/pkg/cdi"
	"tags.cncf.io/container-device-interface/specs-go"
)

type envvar discover.EnvVar

func (d envvar) toEdits() *cdi.ContainerEdits {
	return &cdi.ContainerEdits{
		ContainerEdits: &specs.ContainerEdits{
			Env: []string{fmt.Sprintf("%s=%s", d.Name, d.Value)},
		},
	}
}
