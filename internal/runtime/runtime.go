/**
# Copyright (c) 2026, Shanghai Iluvatar CoreX Semiconductor Co., Ltd.
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.
**/

package runtime

import (
	"errors"
	"fmt"
	"path/filepath"

	"gitee.com/deep-spark/ix-container-runtime/internal/config"
	"gitee.com/deep-spark/ix-container-runtime/internal/config/image"
	"gitee.com/deep-spark/ix-container-runtime/internal/modifier"
	"gitee.com/deep-spark/ix-container-runtime/internal/oci"
	"github.com/opencontainers/runtime-spec/specs-go"
)

var (
	defaultRuntime = []string{"docker-runc", "runc", "crun"}
)

func (r rt) Run(argv []string) (rerr error) {
	cfg, err := config.LoadConfig()
	if err != nil {
		return err
	}
	r.applyModeOverride(cfg)

	r.logger.Update(
		cfg.IXContainerRuntimeConfig.DebugFilePath,
		cfg.IXContainerRuntimeConfig.LogLevel,
		argv,
	)
	defer func() {
		if rerr != nil {
			r.logger.Errorf("%v", rerr)
		}
		if err := r.logger.Reset(); err != nil {
			rerr = errors.Join(rerr, fmt.Errorf("failed to reset logger: %v", err))
		}
	}()

	r.logger.Tracef("Running with config: %+v", cfg)

	runtimes := cfg.IXContainerRuntimeConfig.Runtimes
	if len(runtimes) == 0 {
		runtimes = defaultRuntime
	}
	lowLevelRuntime, err := oci.NewLowLevelRuntime(r.logger, runtimes)
	if err != nil {
		return err
	}

	if !oci.HasCreateSubcommand(argv) {
		return lowLevelRuntime.Exec(argv)
	}

	r.logger.Debugf("start to create spec for container")

	ociSpec, err := oci.NewSpec(argv)
	if err != nil {
		r.logger.Errorf("error: NewSpec: %v", err)
		return err
	}

	rawSpec, err := ociSpec.Load()
	if err != nil {
		r.logger.Errorf("error: load spec: %v", err)
		return err
	}

	img, err := image.NewCUDAImageFromSpec(rawSpec, cfg)
	if err != nil {
		r.logger.Errorf("new cuda image from spec: %v", err)
		return err
	}

	rootfs := resolveAbsoluteRootfs(rawSpec, argv)
	r.logger.Debugf("rootfs: %s", rootfs)

	var mergeModifier oci.SpecModifier
	if len(img.VisibleDevices()) == 0 {
		r.logger.Infof("No modification required; no devices requested")
	} else {
		var err error
		mergeModifier, err = modifier.NewModifiers(r.logger, img, cfg, rootfs)
		if err != nil {
			return err
		}
	}
	return oci.NewModifyingRuntimeWrapper(r.logger, lowLevelRuntime, ociSpec, mergeModifier).Exec(argv)
}

func (r rt) applyModeOverride(cfg *config.Config) {
	if r.modeOverride == "" || cfg == nil {
		return
	}
	cfg.IXContainerRuntimeConfig.Mode = r.modeOverride
}

func resolveAbsoluteRootfs(spec *specs.Spec, argv []string) string {
	if spec == nil || spec.Root == nil || spec.Root.Path == "" {
		return ""
	}
	rootfs := spec.Root.Path
	if filepath.IsAbs(rootfs) {
		return rootfs
	}
	bundleDir, err := oci.GetBundleDir(argv)
	if err != nil {
		return rootfs
	}
	return filepath.Join(bundleDir, rootfs)
}
