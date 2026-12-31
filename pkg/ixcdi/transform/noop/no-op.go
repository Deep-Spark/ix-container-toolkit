/**
# Copyright (c) 2026, Shanghai Iluvatar CoreX Semiconductor Co., Ltd.
**/

package noop

import (
	"tags.cncf.io/container-device-interface/specs-go"

	"gitee.com/deep-spark/ix-container-runtime/pkg/ixcdi/transform"
)

type noop struct{}

var _ transform.Transformer = (*noop)(nil)

func New() transform.Transformer {
	return noop{}
}

func (n noop) Transform(spec *specs.Spec) error {
	return nil
}
