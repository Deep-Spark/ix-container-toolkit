//go:build !linux

/**
# Copyright (c) 2026, Shanghai Iluvatar CoreX Semiconductor Co., Ltd.
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
# http://www.apache.org/licenses/LICENSE-2.0
**/

package symlinks

import (
	"fmt"
	"os"
	"path/filepath"

	securejoin "github.com/cyphar/filepath-securejoin"
	"github.com/google/uuid"
)

func createSymlinkInRoot(containerRoot, target, link string) error {
	linkParent, err := securejoin.SecureJoin(containerRoot, filepath.Dir(link))
	if err != nil {
		return fmt.Errorf("failed to resolve link parent in container root: %w", err)
	}
	if err := os.MkdirAll(linkParent, 0o755); err != nil {
		return fmt.Errorf("failed to create link parent: %w", err)
	}

	linkPath := filepath.Join(linkParent, filepath.Base(link))
	if currentTarget, err := os.Readlink(linkPath); err == nil && currentTarget == target {
		return nil
	}
	tmpPath := linkPath + "-" + uuid.NewString()
	if err := os.Symlink(target, tmpPath); err != nil {
		return fmt.Errorf("failed to create temporary symlink: %w", err)
	}
	if err := os.Rename(tmpPath, linkPath); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("failed to replace symlink: %w", err)
	}
	return nil
}
