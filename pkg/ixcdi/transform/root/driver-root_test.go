/**
# Copyright (c) 2026, Shanghai Iluvatar CoreX Semiconductor Co., Ltd.
**/

package root

import (
	"testing"

	"tags.cncf.io/container-device-interface/specs-go"
)

func TestDriverTransformer(t *testing.T) {
	testCases := []struct {
		description      string
		driverRoot       string
		targetDriverRoot string
		devRoot          string
		targetDevRoot    string
		spec             *specs.Spec
		expectedSpec     *specs.Spec
	}{
		{
			description:      "dev root not specified",
			driverRoot:       "/driver-root",
			targetDriverRoot: "/host/driver/root/",
			spec: &specs.Spec{
				ContainerEdits: specs.ContainerEdits{
					Mounts: []*specs.Mount{
						{
							HostPath:      "/driver-root/host/path",
							ContainerPath: "/driver-root/container/path",
						},
					},
					DeviceNodes: []*specs.DeviceNode{
						{
							HostPath: "/driver-root/dev/host/path",
							Path:     "/driver-root/dev/container/path",
						},
					},
				},
			},
			expectedSpec: &specs.Spec{
				ContainerEdits: specs.ContainerEdits{
					Mounts: []*specs.Mount{
						{
							HostPath:      "/host/driver/root/host/path",
							ContainerPath: "/driver-root/container/path",
						},
					},
					DeviceNodes: []*specs.DeviceNode{
						{
							HostPath: "/host/driver/root/dev/host/path",
							Path:     "/driver-root/dev/container/path",
						},
					},
				},
			},
		},
		{
			description:      "separate target dev root",
			driverRoot:       "/driver-root",
			targetDriverRoot: "/host/driver/root/",
			devRoot:          "/",
			targetDevRoot:    "/dev/root/",
			spec: &specs.Spec{
				ContainerEdits: specs.ContainerEdits{
					Mounts: []*specs.Mount{
						{
							HostPath:      "/driver-root/host/path",
							ContainerPath: "/driver-root/container/path",
						},
					},
					DeviceNodes: []*specs.DeviceNode{
						{
							HostPath: "/dev/host/path",
							Path:     "/dev/container/path",
						},
					},
				},
			},
			expectedSpec: &specs.Spec{
				ContainerEdits: specs.ContainerEdits{
					Mounts: []*specs.Mount{
						{
							HostPath:      "/host/driver/root/host/path",
							ContainerPath: "/driver-root/container/path",
						},
					},
					DeviceNodes: []*specs.DeviceNode{
						{
							HostPath: "/dev/root/dev/host/path",
							Path:     "/dev/container/path",
						},
					},
				},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.description, func(t *testing.T) {
			err := NewDriverTransformer(
				WithDriverRoot(tc.driverRoot),
				WithTargetDriverRoot(tc.targetDriverRoot),
				WithDevRoot(tc.devRoot),
				WithTargetDevRoot(tc.targetDevRoot),
			).Transform(tc.spec)
			if err != nil {
				t.Fatal(err)
			}
			assertSpecEqual(t, tc.spec, tc.expectedSpec)
		})
	}
}
