/*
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
*/

package discover

import (
	"path/filepath"
	"strings"

	"gitee.com/deep-spark/ix-container-runtime/internal/logger"
	"gitee.com/deep-spark/ix-container-runtime/pkg/lookup"
)

// mounts is a generic discoverer for Mounts. It is customized by specifying the
// required entities as a list and a Locator that is used to find the target mounts
// based on the entry in the list.
type mounts struct {
	None
	logger   logger.Interface
	lookup   lookup.Locator
	root     string
	required []string
}

var _ Discover = (*mounts)(nil)

// NewMounts creates a discoverer for the required mounts using the specified locator.
func NewMounts(log logger.Interface, locator lookup.Locator, root string, required []string) Discover {
	return WithCache(newMounts(log, locator, root, required))
}

// newMounts creates a discoverer for the required mounts using the specified locator.
func newMounts(log logger.Interface, locator lookup.Locator, root string, required []string) *mounts {
	if log == nil {
		log = &logger.NullLogger{}
	}
	return &mounts{
		logger:   log,
		lookup:   locator,
		root:     filepath.Join("/", root),
		required: required,
	}
}

func (d *mounts) Mounts() ([]Mount, error) {
	if d.lookup == nil {
		return d.mountsFromRequired(), nil
	}

	var mounts []Mount
	seen := make(map[string]bool)
	for _, candidate := range d.required {
		d.logger.Debugf("Locating %v", candidate)
		located, err := d.lookup.Locate(candidate)
		if err != nil {
			d.logger.Warningf("Could not locate %v: %v", candidate, err)
			continue
		}
		if len(located) == 0 {
			d.logger.Warningf("Missing %v", candidate)
			continue
		}
		d.logger.Debugf("Located %v as %v", candidate, located)
		for _, p := range located {
			if seen[p] {
				d.logger.Debugf("Skipping duplicate mount %v", p)
				continue
			}

			r := d.relativeTo(p)
			if r == "" {
				r = p
			}

			d.logger.Infof("Selecting %v as %v", p, r)
			mounts = append(mounts, Mount{
				HostPath: p,
				Path:     r,
				Options: []string{
					"ro",
					"nosuid",
					"nodev",
					"rbind",
					"rprivate",
				},
			})
			seen[p] = true
		}
	}

	return mounts, nil
}

func (d *mounts) mountsFromRequired() []Mount {
	var mounts []Mount
	for _, path := range d.required {
		if path == "" {
			continue
		}
		r := d.relativeTo(path)
		if r == "" {
			r = path
		}
		mounts = append(mounts, Mount{
			HostPath: path,
			Path:     r,
			Options: []string{
				"ro",
				"nosuid",
				"nodev",
				"rbind",
				"rprivate",
			},
		})
	}
	return mounts
}

// withContainerMountDir remaps discovered mount paths into containerDir/basename.
// NewMounts itself only strips the locator root.
func withContainerMountDir(d Discover, containerDir string) Discover {
	if d == nil {
		return None{}
	}
	if containerDir == "" {
		return d
	}
	return &containerDirMounts{Discover: d, containerDir: containerDir}
}

type containerDirMounts struct {
	Discover
	containerDir string
}

func (d *containerDirMounts) Mounts() ([]Mount, error) {
	mounts, err := d.Discover.Mounts()
	if err != nil || len(mounts) == 0 {
		return mounts, err
	}
	out := make([]Mount, len(mounts))
	copy(out, mounts)
	for i := range out {
		out[i].Path = filepath.Join(d.containerDir, filepath.Base(out[i].HostPath))
	}
	return out, nil
}

func (d *mounts) relativeTo(path string) string {
	if d.root == "/" {
		return path
	}
	return strings.TrimPrefix(path, d.root)
}
