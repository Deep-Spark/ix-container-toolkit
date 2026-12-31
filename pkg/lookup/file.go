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

// file can be used to locate file (or file-like elements) at a specified set of
// prefixes. The validity of a file is determined by a filter function.
type file struct {
	builder
	prefixes []string
}

// builder defines the builder for a file locator.
type builder struct {
	logger      logger.Interface
	root        string
	searchPaths []string
	filter      func(string) error
	count       int
	isOptional  bool
}

type Option func(*builder)

func WithLogger(log logger.Interface) Option {
	return func(f *builder) {
		f.logger = log
	}
}

func WithRoot(root string) Option {
	return func(f *builder) {
		f.root = root
	}
}

func WithSearchPaths(paths ...string) Option {
	return func(f *builder) {
		f.searchPaths = paths
	}
}

func WithCount(count int) Option {
	return func(f *builder) {
		f.count = count
	}
}

func WithFilter(assert func(string) error) Option {
	return func(f *builder) {
		f.filter = assert
	}
}

func getSearchPrefixes(root string, prefixes ...string) []string {
	seen := make(map[string]bool)
	var uniquePrefixes []string
	for _, p := range prefixes {
		path := resolveUnderRoot(root, filepath.Join(root, p))
		if path == "" || seen[path] {
			continue
		}
		seen[path] = true
		uniquePrefixes = append(uniquePrefixes, path)
	}

	if len(uniquePrefixes) == 0 {
		uniquePrefixes = append(uniquePrefixes, root)
	}

	return uniquePrefixes
}

// resolveUnderRoot walks path under root. Absolute symlink targets are remapped
// into root (chroot), e.g. /host/usr/local/corex -> /usr/local/corex-5.0.0
// becomes /host/usr/local/corex-5.0.0 instead of escaping to the container root.
func resolveUnderRoot(root, path string) string {
	root = filepath.Clean(root)
	path = filepath.Clean(path)
	if root == "" || root == "." {
		return path
	}

	rel, err := filepath.Rel(root, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return path
	}

	parts := strings.Split(rel, string(filepath.Separator))
	current := root
	for i, part := range parts {
		if part == "" || part == "." {
			continue
		}
		next := filepath.Join(current, part)
		info, err := os.Lstat(next)
		if err != nil {
			return filepath.Join(append([]string{current}, parts[i:]...)...)
		}
		if info.Mode()&os.ModeSymlink == 0 {
			current = next
			continue
		}
		target, err := os.Readlink(next)
		if err != nil {
			return path
		}
		if filepath.IsAbs(target) {
			current = filepath.Join(root, target)
		} else {
			current = filepath.Join(filepath.Dir(next), target)
		}
		current = filepath.Clean(current)
	}
	return current
}

func (o builder) build() *file {
	f := file{
		builder: o,
		// Since the `Locate` implementations rely on the root already being specified we update
		// the prefixes to include the root.
		prefixes: getSearchPrefixes(o.root, o.searchPaths...),
	}
	return &f
}

func (p file) Locate(pattern string) ([]string, error) {
	var filenames []string

	p.logger.Tracef("Locating %q in %v\n", pattern, p.prefixes)
visit:
	for _, prefix := range p.prefixes {
		pathPattern := filepath.Join(prefix, pattern)
		candidates, err := filepath.Glob(pathPattern)
		if err != nil {
			p.logger.Tracef("Checking pattern '%v' failed: %v", pathPattern, err)
		}

		for _, candidate := range candidates {
			p.logger.Tracef("Checking candidate '%v'\n", candidate)
			err := p.filter(candidate)
			if err != nil {
				p.logger.Tracef("Candidate '%v' does not meet requirements: %v\n", candidate, err)
				continue
			}
			filenames = append(filenames, candidate)
			if p.count > 0 && len(filenames) == p.count {
				p.logger.Tracef("Found %d candidates; ignoring further candidates\n", len(filenames))
				break visit
			}
		}
	}

	if !p.isOptional && len(filenames) == 0 {
		return nil, fmt.Errorf("pattern %v %w", pattern, ErrNotFound)
	}
	return filenames, nil
}

func newFileLocator(opts ...Option) *file {
	return newBuilder(opts...).build()
}

func newBuilder(opts ...Option) *builder {
	o := &builder{}
	for _, opt := range opts {
		opt(o)
	}

	if o.logger == nil {
		o.logger = &logger.NullLogger{}
	}
	if o.filter == nil {
		o.filter = assertFile
	}
	return o
}

// NewFileLocator creates a locator for regular files.
func NewFileLocator(opts ...Option) Locator {
	return newFileLocator(opts...)
}

// assertFile checks whether the specified path is a regular file
func assertFile(filename string) error {
	info, err := os.Stat(filename)
	if err != nil {
		return fmt.Errorf("error getting info for %v: %v", filename, err)
	}

	if info.IsDir() {
		return fmt.Errorf("specified path '%v' is a directory", filename)
	}

	return nil
}

// AssertRegularFile checks that the path is a regular file and not a symlink.
// Driver library mounts use this so SONAME symlinks (e.g. libcuda.so) are
// recreated in the container by the create-symlinks hook instead of bind-mounted.
func AssertRegularFile(filename string) error {
	info, err := os.Lstat(filename)
	if err != nil {
		return fmt.Errorf("error getting info for %v: %v", filename, err)
	}

	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("specified path '%v' is a symlink", filename)
	}

	if info.IsDir() {
		return fmt.Errorf("specified path '%v' is a directory", filename)
	}

	if !info.Mode().IsRegular() {
		return fmt.Errorf("specified path '%v' is not a regular file", filename)
	}

	return nil
}
