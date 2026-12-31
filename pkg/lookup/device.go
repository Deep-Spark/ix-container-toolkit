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

package lookup

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gitee.com/deep-spark/ix-container-runtime/internal/logger"
)

// charDeviceLocator finds device nodes under a (possibly non-default) root.
// Absolute paths such as /dev/iluvatar0 are resolved as <root>/dev/iluvatar0.
type charDeviceLocator struct {
	logger logger.Interface
	root   string
}

// NewCharDeviceLocator locates character-device nodes relative to the configured root.
func NewCharDeviceLocator(opts ...Option) Locator {
	o := newBuilder(opts...)
	root := o.root
	if root == "" {
		root = "/"
	}
	return &charDeviceLocator{
		logger: o.logger,
		root:   filepath.Clean(root),
	}
}

func (l *charDeviceLocator) Locate(pattern string) ([]string, error) {
	if pattern == "" {
		return nil, fmt.Errorf("pattern %v %w", pattern, ErrNotFound)
	}

	var candidates []string
	if filepath.IsAbs(pattern) {
		rel := strings.TrimPrefix(filepath.Clean(pattern), string(os.PathSeparator))
		candidates = append(candidates, filepath.Join(l.root, rel))
	} else {
		candidates = append(candidates,
			filepath.Join(l.root, pattern),
			filepath.Join(l.root, "dev", pattern),
		)
	}

	var filenames []string
	seen := make(map[string]bool)
	for _, candidate := range candidates {
		matches, err := filepath.Glob(candidate)
		if err != nil {
			l.logger.Tracef("Checking pattern '%v' failed: %v", candidate, err)
			continue
		}
		for _, match := range matches {
			if seen[match] {
				continue
			}
			if err := assertExistingNode(match); err != nil {
				l.logger.Tracef("Candidate '%v' does not meet requirements: %v", match, err)
				continue
			}
			seen[match] = true
			filenames = append(filenames, match)
		}
	}

	if len(filenames) == 0 {
		return nil, fmt.Errorf("pattern %v %w", pattern, ErrNotFound)
	}
	return filenames, nil
}

func assertExistingNode(filename string) error {
	info, err := os.Lstat(filename)
	if err != nil {
		return fmt.Errorf("error getting info for %v: %v", filename, err)
	}
	if info.IsDir() {
		return fmt.Errorf("specified path '%v' is a directory", filename)
	}
	return nil
}
