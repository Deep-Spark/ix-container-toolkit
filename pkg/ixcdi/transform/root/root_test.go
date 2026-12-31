package root

import (
	"reflect"
	"testing"

	"tags.cncf.io/container-device-interface/specs-go"
)

func assertSpecEqual(t *testing.T, got, want *specs.Spec) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("spec mismatch\ngot:  %#v\nwant: %#v", got, want)
	}
}

func TestNoopWhenRootsMatch(t *testing.T) {
	spec := &specs.Spec{
		ContainerEdits: specs.ContainerEdits{
			Mounts: []*specs.Mount{
				{HostPath: "/a/lib.so", ContainerPath: "/lib.so"},
			},
		},
	}
	err := New(WithRoot("/a"), WithTargetRoot("/a")).Transform(spec)
	if err != nil {
		t.Fatal(err)
	}
	if spec.ContainerEdits.Mounts[0].HostPath != "/a/lib.so" {
		t.Fatalf("expected no-op, got %q", spec.ContainerEdits.Mounts[0].HostPath)
	}
}
