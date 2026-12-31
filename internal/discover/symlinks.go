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
	"sort"
	"strings"

	"gitee.com/deep-spark/ix-container-runtime/internal/logger"
)

type additionalSymlinks struct {
	logger logger.Interface
	Discover
	hookCreator HookCreator
}

// WithDriverDotSoSymlinks adds a create-symlinks hook for host driver library
// SONAME links (libcuda.so*, IMEX libs, …) next to discovered library mounts.
func WithDriverDotSoSymlinks(log logger.Interface, mounts Discover, hookCreator HookCreator) Discover {
	if log == nil {
		log = &logger.NullLogger{}
	}
	return &additionalSymlinks{
		logger:      log,
		Discover:    mounts,
		hookCreator: hookCreator,
	}
}

func (d *additionalSymlinks) Hooks() ([]Hook, error) {
	mounts, err := d.Mounts()
	if err != nil {
		return nil, fmt.Errorf("failed to get library mounts: %v", err)
	}
	hooks, err := d.Discover.Hooks()
	if err != nil {
		return nil, fmt.Errorf("failed to get hooks: %v", err)
	}

	links := mirrorLibrarySymlinkChain(d.logger, mounts)
	if len(links) == 0 {
		return hooks, nil
	}

	createSymlinkHooks, err := d.hookCreator.Create(CreateSymlinksHook, links...).Hooks()
	if err != nil {
		return nil, fmt.Errorf("failed to create symlink hook: %v", err)
	}
	return append(hooks, createSymlinkHooks...), nil
}

// driverLibrarySymlinkPrefixes are SONAME families recreated via create-symlinks
// (regular versioned files are bind-mounted; .so / .so.N links are not).
var driverLibrarySymlinkPrefixes = []string{
	"libcuda.so",
	"libbmemlink_driver.so",
	"libimex_api.so",
	"libimexd_runtime.so",
}

func driverLibrarySymlinkGlob(path string) (string, bool) {
	base := filepath.Base(path)
	for _, prefix := range driverLibrarySymlinkPrefixes {
		if strings.HasPrefix(base, prefix) {
			return prefix + "*", true
		}
	}
	return "", false
}

// mirrorLibrarySymlinkChain converts host driver-library SONAME symlinks into
// target::link specifications for the create-symlinks hook.
func mirrorLibrarySymlinkChain(log logger.Interface, mounts []Mount) []string {
	seen := make(map[string]struct{})
	seenSpec := make(map[string]struct{})
	var links []string
	for _, m := range mounts {
		glob, ok := driverLibrarySymlinkGlob(m.HostPath)
		if !ok {
			continue
		}
		hostDir := filepath.Dir(m.HostPath)
		key := hostDir + "\x00" + glob
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}

		for _, spec := range librarySymlinkSpecs(log, hostDir, filepath.Dir(m.Path), glob) {
			if _, ok := seenSpec[spec]; ok {
				continue
			}
			seenSpec[spec] = struct{}{}
			links = append(links, spec)
		}
	}
	sort.Strings(links)
	log.Infof("discovered %d symlinks %v", len(links), links)
	return links
}

// librarySymlinkSpecs lists entries matching glob in hostDir and emits a
// create-symlinks spec for each same-directory symlink whose target also
// exists in that family (regular file or another symlink in the chain).
func librarySymlinkSpecs(log logger.Interface, hostDir, containerDir, glob string) []string {
	hostDir, err := resolveRealPath(hostDir)
	if err != nil {
		return nil
	}

	paths, err := filepath.Glob(filepath.Join(hostDir, glob))
	if err != nil {
		return nil
	}

	present := make(map[string]struct{}, len(paths))
	type symlink struct{ name, target string }
	var candidates []symlink
	for _, path := range paths {
		info, err := os.Lstat(path)
		if err != nil {
			continue
		}
		name := filepath.Base(path)
		present[name] = struct{}{}
		if info.Mode()&os.ModeSymlink == 0 {
			continue
		}
		target, err := os.Readlink(path)
		if err != nil {
			log.Warningf("ignoring invalid driver library symlink %s: %v", path, err)
			continue
		}
		candidates = append(candidates, symlink{name, target})
	}

	var specs []string
	for _, s := range candidates {
		targetBase, ok := sameDirLinkTarget(hostDir, s.target)
		if !ok {
			continue
		}
		if _, ok := present[targetBase]; !ok {
			continue
		}
		specs = append(specs, fmt.Sprintf("%s::%s",
			targetBase,
			filepath.Join(containerDir, s.name),
		))
	}
	return specs
}

func resolveAbsPath(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	return filepath.Clean(abs), nil
}

func resolveRealPath(path string) (string, error) {
	abs, err := resolveAbsPath(path)
	if err != nil {
		return "", err
	}
	if real, err := filepath.EvalSymlinks(abs); err == nil {
		return real, nil
	}
	return abs, nil
}

func sameDirLinkTarget(libDir, target string) (string, bool) {
	var absTarget string
	if filepath.IsAbs(target) {
		absTarget = filepath.Clean(target)
	} else {
		absTarget = filepath.Clean(filepath.Join(libDir, target))
	}
	parent, err := resolveRealPath(filepath.Dir(absTarget))
	if err != nil || parent != libDir {
		return "", false
	}
	return filepath.Base(absTarget), true
}
