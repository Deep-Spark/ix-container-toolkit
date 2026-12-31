//go:build linux

// SPDX-License-Identifier: Apache-2.0

package ldconfig

import (
	"fmt"
	"os"
	"strconv"
	"syscall"

	"github.com/opencontainers/runc/libcontainer/dmz"
)

// SafeExec clones the executable into a sealed file before executing it.
func SafeExec(path string, args []string, envv []string) error {
	safeExe, err := cloneBinary(path)
	if err != nil {
		return syscall.Exec(path, args, envv)
	}
	defer safeExe.Close()
	return syscall.Exec("/proc/self/fd/"+strconv.Itoa(int(safeExe.Fd())), args, envv)
}

func cloneBinary(path string) (*os.File, error) {
	exe, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("opening current binary: %w", err)
	}
	defer exe.Close()
	stat, err := exe.Stat()
	if err != nil {
		return nil, fmt.Errorf("checking %v size: %w", path, err)
	}
	return dmz.CloneBinary(exe, stat.Size(), path, os.TempDir())
}
