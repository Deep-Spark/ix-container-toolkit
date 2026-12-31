/**
# Copyright (c) 2026, Shanghai Iluvatar CoreX Semiconductor Co., Ltd.
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
# http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.
**/

package ldconfig

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/prometheus/procfs"
)

const (
	ldsoconfdFilenamePattern           = "00-ixcr-*.conf"
	ldsoconfdSystemDirsFilenamePattern = "zz-ixcr-*.conf"
	defaultTopLevelLdsoconfFilePath    = "/etc/ld.so.conf"
	defaultLdsoconfdDir                = "/etc/ld.so.conf.d"
)

type Ldconfig struct {
	ldconfigPath          string
	inRoot                string
	isDebianLikeHost      bool
	isDebianLikeContainer bool
	noPivotRoot           bool
	directories           []string
}

// NewRunner creates a reexec command that updates the cache inside containerRoot.
func NewRunner(id, ldconfigPath, containerRoot string, additionalArgs ...string) (*exec.Cmd, error) {
	ldconfigPath = strings.TrimPrefix(ldconfigPath, "@")
	ldconfigPath = normalizeHostLdconfigPath(ldconfigPath)
	args := []string{
		id,
		"--ldconfig-path", ldconfigPath,
		"--container-root", containerRoot,
	}
	if isDebianLike() {
		args = append(args, "--is-debian-like-host")
	}
	if noPivotRoot() {
		args = append(args, "--no-pivot")
	}
	args = append(args, additionalArgs...)
	return createReexecCommand(args)
}

func normalizeHostLdconfigPath(path string) string {
	trimmed := strings.TrimSuffix(path, ".real")
	if _, err := os.Stat(trimmed + ".real"); err == nil {
		return trimmed + ".real"
	}
	return trimmed
}

// NewFromArgs constructs an updater from reexec arguments.
func NewFromArgs(args ...string) (*Ldconfig, error) {
	if len(args) < 1 {
		return nil, fmt.Errorf("incorrect arguments: %v", args)
	}
	fs := flag.NewFlagSet("ldconfig-options", flag.ContinueOnError)
	ldconfigPath := fs.String("ldconfig-path", "", "path to host ldconfig")
	containerRoot := fs.String("container-root", "", "container root")
	isDebianLikeHost := fs.Bool("is-debian-like-host", false, "host is Debian-like")
	noPivot := fs.Bool("no-pivot", false, "do not use pivot_root")
	if err := fs.Parse(args[1:]); err != nil {
		return nil, err
	}
	if *ldconfigPath == "" {
		return nil, fmt.Errorf("an ldconfig path must be specified")
	}
	if *containerRoot == "" || *containerRoot == "/" {
		return nil, fmt.Errorf("ldconfig must be run in the non-system root")
	}
	return &Ldconfig{
		ldconfigPath:     *ldconfigPath,
		inRoot:           *containerRoot,
		isDebianLikeHost: *isDebianLikeHost,
		noPivotRoot:      *noPivot,
		directories:      fs.Args(),
	}, nil
}

// UpdateLDCache updates glibc's cache and musl's search path inside the container.
func (l *Ldconfig) UpdateLDCache() error {
	ldconfigPath, err := l.prepareRoot()
	if err != nil {
		return err
	}
	l.isDebianLikeContainer = isDebianLike()

	if err := ensureLdsoconfFile(defaultTopLevelLdsoconfFilePath, defaultLdsoconfdDir); err != nil {
		return fmt.Errorf("failed to ensure ld.so.conf file: %w", err)
	}
	filteredDirectories, err := l.filterDirectories(defaultTopLevelLdsoconfFilePath, l.directories...)
	if err != nil {
		return err
	}
	args := []string{
		filepath.Base(ldconfigPath),
		"-f", defaultTopLevelLdsoconfFilePath,
		"-C", "/etc/ld.so.cache",
	}
	if err := createLdsoconfdFile(defaultLdsoconfdDir, ldsoconfdFilenamePattern, filteredDirectories...); err != nil {
		return fmt.Errorf("failed to write %s drop-in: %w", ldsoconfdFilenamePattern, err)
	}
	systemSearchPaths := l.getSystemSearchPaths()
	if err := createLdsoconfdFile(defaultLdsoconfdDir, ldsoconfdSystemDirsFilenamePattern, systemSearchPaths...); err != nil {
		return fmt.Errorf("failed to write %s drop-in: %w", ldsoconfdSystemDirsFilenamePattern, err)
	}
	if err := createMuslPathFileIfRequired(append(filteredDirectories, systemSearchPaths...)...); err != nil {
		return fmt.Errorf("failed to update .path file for musl: %w", err)
	}
	return SafeExec(ldconfigPath, args, nil)
}

func (l *Ldconfig) prepareRoot() (string, error) {
	info, err := os.Stat(l.inRoot)
	if err != nil {
		return "", fmt.Errorf("failed to open root: %w", err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("container root is not a directory: %s", l.inRoot)
	}
	if err := mountProc(l.inRoot); err != nil {
		return "", fmt.Errorf("error mounting /proc: %w", err)
	}
	ldconfigPath, err := mountLdConfig(l.ldconfigPath, l.inRoot)
	if err != nil {
		return "", fmt.Errorf("error mounting host ldconfig: %w", err)
	}
	if err := l.pivotRoot(l.inRoot); err != nil {
		return "", fmt.Errorf("error running pivot_root: %w", err)
	}
	return ldconfigPath, nil
}

func (l *Ldconfig) filterDirectories(configFilePath string, directories ...string) ([]string, error) {
	ldconfigDirs, err := l.getLdsoconfDirectories(configFilePath)
	if err != nil {
		return nil, err
	}
	var filtered []string
	for _, d := range directories {
		if _, exists := ldconfigDirs[d]; exists {
			continue
		}
		filtered = append(filtered, d)
		ldconfigDirs[d] = struct{}{}
	}
	return filtered, nil
}

func createLdsoconfdFile(dir, pattern string, dirs ...string) error {
	if len(dirs) == 0 {
		return nil
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create ld.so.conf.d: %w", err)
	}
	f, err := os.CreateTemp(dir, pattern)
	if err != nil {
		return fmt.Errorf("failed to create config file: %w", err)
	}
	defer f.Close()
	if err := outputListToFile(f, dirs...); err != nil {
		return err
	}
	if err := f.Chmod(0644); err != nil {
		return fmt.Errorf("failed to chmod config file: %w", err)
	}
	return nil
}

func outputListToFile(w io.Writer, dirs ...string) error {
	added := make(map[string]bool)
	for _, dir := range dirs {
		if added[dir] {
			continue
		}
		if _, err := fmt.Fprintf(w, "%s\n", dir); err != nil {
			return fmt.Errorf("failed to update config file: %w", err)
		}
		added[dir] = true
	}
	return nil
}

func ensureLdsoconfFile(path, confDir string) error {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		if os.IsExist(err) {
			return nil
		}
		return fmt.Errorf("failed to create top-level ld.so.conf file: %w", err)
	}
	defer f.Close()
	if _, err := f.WriteString("include " + confDir + "/*.conf\n"); err != nil {
		return fmt.Errorf("failed to write to top-level ld.so.conf file: %w", err)
	}
	return nil
}

func (l *Ldconfig) getLdsoconfDirectories(configFilePath string) (map[string]struct{}, error) {
	dirs := make(map[string]struct{})
	for _, d := range l.getSystemSearchPaths() {
		dirs[d] = struct{}{}
	}
	processed := make(map[string]bool)
	files := []string{configFilePath}
	for len(files) > 0 {
		filename := files[0]
		files = files[1:]
		if filename == "" || processed[filename] {
			continue
		}
		processed[filename] = true
		discoveredDirs, includedFiles, err := processLdsoconfFile(filename)
		if err != nil {
			return nil, err
		}
		files = append(files, includedFiles...)
		for _, d := range discoveredDirs {
			dirs[d] = struct{}{}
		}
	}
	return dirs, nil
}

func (l *Ldconfig) getSystemSearchPaths() []string {
	if l.isDebianLikeContainer {
		return debianSystemSearchPaths()
	}
	return nonDebianSystemSearchPaths()
}

func processLdsoconfFile(filename string) ([]string, []string, error) {
	f, err := os.Open(filename)
	if os.IsNotExist(err) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	var directories, includes []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		switch {
		case line == "" || strings.HasPrefix(line, "#"):
			continue
		case strings.HasPrefix(line, "include "):
			matches, err := filepath.Glob(strings.TrimPrefix(line, "include "))
			if err == nil {
				includes = append(includes, matches...)
			}
		default:
			directories = append(directories, line)
		}
	}
	return directories, includes, scanner.Err()
}

func createMuslPathFileIfRequired(dirs ...string) error {
	if len(dirs) == 0 || !isMusl() {
		return nil
	}
	var path string
	switch runtime.GOARCH {
	case "amd64":
		path = "/etc/ld-musl-x86_64.path"
	case "arm64":
		path = "/etc/ld-musl-aarch64.path"
	default:
		return nil
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_RDWR, 0644)
	if err != nil {
		return fmt.Errorf("could not open .path file: %w", err)
	}
	defer f.Close()
	return outputListToFile(f, dirs...)
}

func isMusl() bool {
	info, err := os.Stat("/etc/alpine-release")
	return err == nil && !info.IsDir()
}

func isDebianLike() bool {
	info, err := os.Stat("/etc/debian_version")
	return err == nil && !info.IsDir()
}

func nonDebianSystemSearchPaths() []string {
	paths := []string{"/lib", "/usr/lib"}
	switch runtime.GOARCH {
	case "amd64":
		paths = append(paths, "/lib64", "/usr/lib64", "/libx32", "/usr/libx32")
	case "arm64":
		paths = append(paths, "/lib64", "/usr/lib64")
	}
	return paths
}

func debianSystemSearchPaths() []string {
	var paths []string
	switch runtime.GOARCH {
	case "amd64":
		paths = append(paths, "/lib/x86_64-linux-gnu", "/usr/lib/x86_64-linux-gnu")
	case "arm64":
		paths = append(paths, "/lib/aarch64-linux-gnu", "/usr/lib/aarch64-linux-gnu")
	}
	return append(paths, "/lib", "/usr/lib")
}

func (l *Ldconfig) pivotRoot(root string) error {
	if l.noPivotRoot {
		return msMoveRoot(root)
	}
	return pivotRoot(root)
}

func noPivotRoot() bool {
	rootFsType, err := getRootfsType("/")
	return err == nil && rootFsType == "rootfs"
}

func getRootfsType(path string) (string, error) {
	self, err := procfs.Self()
	if err != nil {
		return "", err
	}
	stats, err := self.MountStats()
	if err != nil {
		return "", err
	}
	for _, stat := range stats {
		if stat.Mount == path {
			return stat.Type, nil
		}
	}
	return "", fmt.Errorf("mount stats for %q not found", path)
}
