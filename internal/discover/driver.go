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

package discover

import (
	"fmt"
	"os"
	"path/filepath"

	"gitee.com/deep-spark/ix-container-runtime/internal/logger"
	"gitee.com/deep-spark/ix-container-runtime/pkg/lookup"
)

// DriverFiles configures discovery of driver libraries and management binaries.
type DriverFiles struct {
	Logger          logger.Interface
	DriverRoot      string
	HookCreator     HookCreator
	Libraries       []string
	Binaries        []string
	ContainerLibDir string
	ContainerBinDir string
}

// NewDriverFiles locates driver libraries and binaries, then attaches symlink
// and ldcache hooks. EnableCudaCompatHook remains disabled unless the hook
// creator explicitly enables it.
func NewDriverFiles(cfg DriverFiles) (Discover, error) {
	log := cfg.Logger
	if log == nil {
		log = &logger.NullLogger{}
	}
	if cfg.HookCreator == nil {
		return nil, fmt.Errorf("hook creator is required")
	}

	root := cfg.DriverRoot
	if root == "" {
		root = "/usr/local/corex"
	}

	libraries := newDriverLibraryMounts(log, root, cfg.ContainerLibDir, cfg.Libraries)
	binaries := newDriverBinaryMounts(log, root, cfg.ContainerBinDir, cfg.Binaries)

	librariesWithSymlinks := WithDriverDotSoSymlinks(log, libraries, cfg.HookCreator)
	updateLDCache, err := NewLDCacheUpdateHook(log, libraries, cfg.HookCreator)
	if err != nil {
		return nil, fmt.Errorf("failed to create ldcache hook: %v", err)
	}

	return Merge(
		librariesWithSymlinks,
		binaries,
		updateLDCache,
		cfg.HookCreator.Create(EnableCudaCompatHook),
	), nil
}

// ResolveLibDir chooses the host library directory under the driver root.
func ResolveLibDir(root string) string {
	lib64 := filepath.Join(root, "lib64")
	if _, err := os.Stat(lib64); err == nil {
		return lib64
	}
	return filepath.Join(root, "lib")
}

var driverLibrarySearchPaths = []string{
	"usr/lib",
	"usr/lib64",
	"usr/local/lib",
	"usr/local/lib64",
	"usr/local/corex/lib",
	"usr/local/corex/lib64",
	"corex/lib",
	"corex/lib64",
	"lib64",
	"lib",
}

var driverBinarySearchPaths = []string{
	"usr/bin",
	"usr/local/bin",
	"usr/local/corex/bin",
	"corex/bin",
	"bin",
}

func newDriverLibraryMounts(log logger.Interface, root, containerLibDir string, required []string) Discover {
	if len(required) == 0 {
		return None{}
	}
	locator := lookup.NewFileLocator(
		lookup.WithLogger(log),
		lookup.WithRoot(root),
		lookup.WithSearchPaths(driverLibrarySearchPaths...),
		lookup.WithFilter(lookup.AssertRegularFile),
	)
	return withContainerMountDir(NewMounts(log, locator, root, required), containerLibDir)
}

func newDriverBinaryMounts(log logger.Interface, root, containerBinDir string, required []string) Discover {
	if len(required) == 0 {
		return None{}
	}
	locator := lookup.NewFileLocator(
		lookup.WithLogger(log),
		lookup.WithRoot(root),
		lookup.WithSearchPaths(driverBinarySearchPaths...),
	)
	return withContainerMountDir(NewMounts(log, locator, root, required), containerBinDir)
}
