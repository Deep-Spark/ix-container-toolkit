/**
# Copyright (c) 2026, Shanghai Iluvatar CoreX Semiconductor Co., Ltd.
**/

package cdi

import (
	"fmt"

	"github.com/opencontainers/runtime-spec/specs-go"
	cdiapi "tags.cncf.io/container-device-interface/pkg/cdi"

	"gitee.com/deep-spark/ix-container-runtime/internal/oci"
)

type fromCDISpec struct {
	cdiSpec *cdiapi.Spec
}

var _ oci.SpecModifier = (*fromCDISpec)(nil)

func (m fromCDISpec) Modify(spec *specs.Spec) error {
	for _, device := range m.cdiSpec.Devices {
		cdiDevice := cdiapi.Device{
			Device: &device,
		}
		if err := cdiDevice.ApplyEdits(spec); err != nil {
			return fmt.Errorf("failed to apply edits for device %q: %v", m.cdiSpec.Kind+"="+device.Name, err)
		}
	}
	return m.cdiSpec.ApplyEdits(spec)
}
