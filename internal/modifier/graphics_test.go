package modifier

import (
	"sort"
	"testing"

	"gitee.com/deep-spark/ix-container-runtime/internal/config/image"
	"gitee.com/deep-spark/ix-container-runtime/internal/logger"
	"github.com/opencontainers/runtime-spec/specs-go"
)

func testImage(t *testing.T, visibleDevices string) image.CUDA {
	t.Helper()
	img, err := image.New(image.WithEnv([]string{image.EnvVarIXVisibleDevices + "=" + visibleDevices}))
	if err != nil {
		t.Fatal(err)
	}
	return img
}

func testDevices() map[uint]IndexDevice {
	return map[uint]IndexDevice{
		0: {
			Index:       0,
			UUID:        "GPU-aaa",
			LinuxDevice: specs.LinuxDevice{Path: "/dev/iluvatar0", Minor: 0},
		},
		1: {
			Index:       1,
			UUID:        "GPU-bbb",
			LinuxDevice: specs.LinuxDevice{Path: "/dev/iluvatar1", Minor: 1},
		},
	}
}

func devicePaths(devices []specs.LinuxDevice) []string {
	var paths []string
	for _, device := range devices {
		paths = append(paths, device.Path)
	}
	sort.Strings(paths)
	return paths
}

func TestGetGPUDevice(t *testing.T) {
	for _, tc := range []struct {
		name     string
		request  string
		expected []string
	}{
		{name: "numeric index", request: "0", expected: []string{"/dev/iluvatar0"}},
		{name: "gpu index", request: "gpu1", expected: []string{"/dev/iluvatar1"}},
		{name: "UUID", request: "GPU-aaa", expected: []string{"/dev/iluvatar0"}},
		{name: "UUID case insensitive", request: "gpu-BBB", expected: []string{"/dev/iluvatar1"}},
		{name: "mixed", request: "GPU-aaa,1", expected: []string{"/dev/iluvatar0", "/dev/iluvatar1"}},
		{name: "all", request: "all", expected: []string{"/dev/iluvatar0", "/dev/iluvatar1"}},
		{name: "unknown UUID", request: "GPU-missing"},
		{name: "none", request: "none"},
		{name: "void", request: "void"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := devicePaths(getGPUDevice(&logger.NullLogger{}, testDevices(), testImage(t, tc.request)))
			if len(got) != len(tc.expected) {
				t.Fatalf("paths: got %v, want %v", got, tc.expected)
			}
			for i := range got {
				if got[i] != tc.expected[i] {
					t.Fatalf("paths: got %v, want %v", got, tc.expected)
				}
			}
		})
	}
}
