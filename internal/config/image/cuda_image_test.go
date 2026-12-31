package image

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/opencontainers/runtime-spec/specs-go"
)

func TestVisibleDevicesPrefersAnnotations(t *testing.T) {
	img, err := New(
		WithEnv([]string{"IX_VISIBLE_DEVICES=1"}),
		WithAnnotations(map[string]string{
			"cdi.k8s.io/ix-gpu": "iluvatar.com/gpu=0",
		}),
		WithAnnotationsPrefixes([]string{"cdi.k8s.io/"}),
	)
	if err != nil {
		t.Fatal(err)
	}
	got := img.VisibleDevices()
	want := []string{"iluvatar.com/gpu=0"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestVisibleDevicesFallsBackToEnv(t *testing.T) {
	img, err := New(
		WithEnv([]string{"IX_VISIBLE_DEVICES=0,1"}),
		WithAnnotationsPrefixes([]string{"cdi.k8s.io/"}),
	)
	if err != nil {
		t.Fatal(err)
	}
	got := img.VisibleDevices()
	want := []string{"0", "1"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestVisibleDevicesFromMounts(t *testing.T) {
	root := DeviceListAsVolumeMountsRoot
	tests := []struct {
		name   string
		mounts []specs.Mount
		want   []string
		accept bool
	}{
		{
			name:   "no mounts",
			accept: true,
		},
		{
			name: "host path is not /dev/null",
			mounts: []specs.Mount{
				{Source: "/not/dev/null", Destination: filepath.Join(root, "GPU0")},
			},
			accept: true,
		},
		{
			name: "container path is not under root",
			mounts: []specs.Mount{
				{Source: "/dev/null", Destination: filepath.Join("/other/prefix", "GPU0")},
			},
			accept: true,
		},
		{
			name: "container path is only root",
			mounts: []specs.Mount{
				{Source: "/dev/null", Destination: root},
			},
			accept: true,
		},
		{
			name: "two devices",
			mounts: []specs.Mount{
				{Source: "/dev/null", Destination: filepath.Join(root, "GPU0")},
				{Source: "/dev/null", Destination: filepath.Join(root, "GPU1")},
			},
			accept: true,
			want:   []string{"GPU0", "GPU1"},
		},
		{
			name: "accept mounts disabled",
			mounts: []specs.Mount{
				{Source: "/dev/null", Destination: filepath.Join(root, "GPU0")},
			},
			accept: false,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			img, err := New(
				WithMounts(tc.mounts),
				WithAcceptDeviceListAsVolumeMounts(tc.accept),
			)
			if err != nil {
				t.Fatal(err)
			}
			got := img.VisibleDevices()
			if len(tc.want) == 0 {
				if len(got) != 0 {
					t.Fatalf("got %v want empty", got)
				}
				return
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %v want %v", got, tc.want)
			}
		})
	}
}

func TestVisibleDevicesMountsOverrideEnv(t *testing.T) {
	img, err := New(
		WithEnv([]string{"IX_VISIBLE_DEVICES=GPU2,GPU3"}),
		WithMounts([]specs.Mount{
			{Source: "/dev/null", Destination: filepath.Join(DeviceListAsVolumeMountsRoot, "GPU0")},
			{Source: "/dev/null", Destination: filepath.Join(DeviceListAsVolumeMountsRoot, "GPU1")},
		}),
		WithAcceptDeviceListAsVolumeMounts(true),
		WithAcceptEnvvarUnprivileged(false),
		WithPrivileged(false),
	)
	if err != nil {
		t.Fatal(err)
	}
	got := img.VisibleDevices()
	want := []string{"GPU0", "GPU1"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestVisibleDevicesIgnoresEnvWhenUnprivileged(t *testing.T) {
	img, err := New(
		WithEnv([]string{"IX_VISIBLE_DEVICES=0"}),
		WithAcceptEnvvarUnprivileged(false),
		WithPrivileged(false),
	)
	if err != nil {
		t.Fatal(err)
	}
	if got := img.VisibleDevices(); len(got) != 0 {
		t.Fatalf("got %v want empty", got)
	}
}

func TestVisibleDevicesAllowsEnvWhenPrivileged(t *testing.T) {
	img, err := New(
		WithEnv([]string{"IX_VISIBLE_DEVICES=0"}),
		WithAcceptEnvvarUnprivileged(false),
		WithPrivileged(true),
	)
	if err != nil {
		t.Fatal(err)
	}
	got := img.VisibleDevices()
	want := []string{"0"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestWantsDriverMountsFromVolumeMounts(t *testing.T) {
	img, err := New(
		WithMounts([]specs.Mount{
			{Source: "/dev/null", Destination: filepath.Join(DeviceListAsVolumeMountsRoot, "0")},
		}),
		WithAcceptDeviceListAsVolumeMounts(true),
	)
	if err != nil {
		t.Fatal(err)
	}
	if !img.WantsDriverMounts() {
		t.Fatal("expected WantsDriverMounts from volume mounts")
	}
}

func TestIsPrivilegedFromSpec(t *testing.T) {
	spec := &specs.Spec{
		Process: &specs.Process{
			Capabilities: &specs.LinuxCapabilities{
				Bounding: []string{capSysAdmin},
			},
		},
	}
	if !isPrivileged(spec) {
		t.Fatal("expected privileged")
	}
	if isPrivileged(&specs.Spec{}) {
		t.Fatal("expected unprivileged")
	}
}
