//go:build !linux

// SPDX-License-Identifier: Apache-2.0

package ldconfig

import "syscall"

func SafeExec(path string, args, envv []string) error {
	return syscall.Exec(path, args, envv)
}
