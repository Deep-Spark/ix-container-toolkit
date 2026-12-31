package generate

import (
	"strings"
	"testing"

	"gitee.com/deep-spark/ix-container-runtime/pkg/ixcdi/spec"
	"github.com/urfave/cli/v2"
)

func TestValidateFlagsFormatAndHooks(t *testing.T) {
	c := command{}

	t.Run("invalid format", func(t *testing.T) {
		opts := options{format: "xml", vendor: "iluvatar.com", class: "gpu"}
		if err := c.validateFlags(&opts); err == nil {
			t.Fatal("expected invalid format to fail")
		}
	})

	t.Run("enable all hooks rejected", func(t *testing.T) {
		opts := options{
			format:       spec.FormatYAML,
			vendor:       "iluvatar.com",
			class:        "gpu",
			enabledHooks: *cli.NewStringSlice("all"),
		}
		if err := c.validateFlags(&opts); err == nil {
			t.Fatal("expected enabling all hooks to fail")
		}
	})

	t.Run("json from filename", func(t *testing.T) {
		opts := options{
			format: spec.FormatYAML,
			output: "/tmp/ix.json",
			vendor: "iluvatar.com",
			class:  "gpu",
		}
		if err := c.validateFlags(&opts); err != nil {
			t.Fatal(err)
		}
		if opts.format != spec.FormatJSON {
			t.Fatalf("format: got %q want json", opts.format)
		}
	})

	t.Run("device-id none implies no-all-device", func(t *testing.T) {
		opts := options{
			format:    spec.FormatYAML,
			vendor:    "iluvatar.com",
			class:     "gpu",
			deviceIDs: *cli.NewStringSlice("none"),
		}
		if err := c.validateFlags(&opts); err != nil {
			t.Fatal(err)
		}
		if !opts.noAllDevice {
			t.Fatal("expected noAllDevice to be set for device-id none")
		}
	})

	t.Run("invalid vendor", func(t *testing.T) {
		opts := options{format: spec.FormatYAML, vendor: "not a vendor", class: "gpu"}
		if err := c.validateFlags(&opts); err == nil {
			t.Fatal("expected invalid vendor to fail")
		}
	})

	t.Run("invalid device-name-strategy", func(t *testing.T) {
		opts := options{
			format:               spec.FormatYAML,
			vendor:               "iluvatar.com",
			class:                "gpu",
			deviceNameStrategies: *cli.NewStringSlice("bogus"),
		}
		err := c.validateFlags(&opts)
		if err == nil || !strings.Contains(err.Error(), "bogus") && !strings.Contains(strings.ToLower(err.Error()), "strategy") && !strings.Contains(err.Error(), "invalid") {
			if err == nil {
				t.Fatal("expected invalid strategy to fail")
			}
		}
	})
}

func TestFormatFromFilename(t *testing.T) {
	if got := formatFromFilename("ix.json"); got != spec.FormatJSON {
		t.Fatalf("got %q", got)
	}
	if got := formatFromFilename("ix.yaml"); got != spec.FormatYAML {
		t.Fatalf("got %q", got)
	}
	if got := formatFromFilename("ix.yml"); got != spec.FormatYAML {
		t.Fatalf("got %q", got)
	}
	if got := formatFromFilename("ix"); got != "" {
		t.Fatalf("got %q", got)
	}
}
