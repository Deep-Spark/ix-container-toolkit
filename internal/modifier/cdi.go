/**
# Copyright (c) 2026, Shanghai Iluvatar CoreX Semiconductor Co., Ltd.
**/

package modifier

import (
	"fmt"
	"strings"

	"tags.cncf.io/container-device-interface/pkg/parser"

	"gitee.com/deep-spark/ix-container-runtime/internal/config"
	"gitee.com/deep-spark/ix-container-runtime/internal/config/image"
	"gitee.com/deep-spark/ix-container-runtime/internal/logger"
	cdimodifier "gitee.com/deep-spark/ix-container-runtime/internal/modifier/cdi"
	"gitee.com/deep-spark/ix-container-runtime/internal/oci"
	"gitee.com/deep-spark/ix-container-runtime/pkg/ixcdi"
)

const (
	automaticDeviceVendor = "runtime.iluvatar.com"
	automaticDeviceClass  = "gpu"
	automaticDeviceKind   = automaticDeviceVendor + "/" + automaticDeviceClass
	automaticDevicePrefix = automaticDeviceKind + "="
)

func newCDIModifier(log logger.Interface, cfg *config.Config, img image.CUDA, isJitCDI bool) (oci.SpecModifier, error) {
	defaultKind := cfg.IXContainerRuntimeConfig.Modes.CDI.DefaultKind
	if defaultKind == "" {
		defaultKind = "iluvatar.com/gpu"
	}
	if isJitCDI {
		defaultKind = automaticDeviceKind
	}

	devices := cdiDeviceRequests(img, defaultKind)
	if len(devices) == 0 {
		log.Debugf("No devices requested; no modification required.")
		return nil, nil
	}

	automaticDevices := filterAutomaticDevices(devices)
	if len(automaticDevices) != len(devices) && len(automaticDevices) > 0 {
		return nil, fmt.Errorf("requesting a CDI device with vendor %q is not supported when requesting other CDI devices", automaticDeviceVendor)
	}
	if len(automaticDevices) > 0 {
		log.Debugf("Using automatic CDI modifier for devices %v", automaticDevices)
		return newJitCDIModifier(log, cfg, img, automaticDevices)
	}

	specDirs := cfg.IXContainerRuntimeConfig.Modes.CDI.SpecDirs
	log.Debugf("Creating CDI modifier for devices: %v", devices)
	return cdimodifier.New(
		cdimodifier.WithLogger(log),
		cdimodifier.WithDevices(devices...),
		cdimodifier.WithSpecDirs(specDirs...),
	)
}

func newJitCDIModifier(log logger.Interface, cfg *config.Config, img image.CUDA, automaticDevices []string) (oci.SpecModifier, error) {
	var ids []string
	for _, d := range automaticDevices {
		ids = append(ids, strings.TrimPrefix(d, automaticDevicePrefix))
	}

	cdilib, err := ixcdi.New(
		ixcdi.WithLogger(log),
		ixcdi.WithVendor(automaticDeviceVendor),
		ixcdi.WithClass(automaticDeviceClass),
		ixcdi.WithDriverRoot(cfg.GetDriverRoot()),
		ixcdi.WithLibraryPath(cfg.LibraryPath()),
		ixcdi.WithLdconfigPath(cfg.NormalizeLDConfigPath()),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to construct CDI library: %w", err)
	}

	spec, err := cdilib.GetSpec(ids...)
	if err != nil {
		return nil, fmt.Errorf("failed to generate in-memory CDI spec: %w", err)
	}

	return cdimodifier.New(
		cdimodifier.WithLogger(log),
		cdimodifier.WithSpec(spec.Raw()),
	)
}

func cdiDeviceRequests(img image.CUDA, defaultKind string) []string {
	seen := make(map[string]bool)
	var devices []string
	for _, name := range img.VisibleDevices() {
		if name == "" {
			name = "none"
		}
		if !parser.IsQualifiedName(name) {
			name = fmt.Sprintf("%s=%s", defaultKind, name)
		}
		if seen[name] {
			continue
		}
		seen[name] = true
		devices = append(devices, name)
	}
	return devices
}

func filterAutomaticDevices(devices []string) []string {
	var automatic []string
	for _, device := range devices {
		if strings.HasPrefix(device, automaticDevicePrefix) {
			automatic = append(automatic, device)
		}
	}
	return automatic
}
