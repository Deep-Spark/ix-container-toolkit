//go:build !linux

// SPDX-License-Identifier: Apache-2.0

package ldconfig

import (
	"fmt"
	"os/exec"
)

func pivotRoot(string) error {
	return fmt.Errorf("not supported")
}

func msMoveRoot(string) error {
	return fmt.Errorf("not supported")
}

func mountLdConfig(string, string) (string, error) {
	return "", fmt.Errorf("not supported")
}

func mountProc(string) error {
	return fmt.Errorf("not supported")
}

func createReexecCommand([]string) (*exec.Cmd, error) {
	return nil, fmt.Errorf("not supported")
}
