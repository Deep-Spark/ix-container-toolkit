//go:build linux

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
	"errors"
	"fmt"
	"os"
	"path/filepath"

	securejoin "github.com/cyphar/filepath-securejoin"
	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
	"golang.org/x/sys/unix"
)

func createSymlinkInRoot(containerRoot, target, link string) error {
	if filepath.Base(filepath.Clean(link)) == "." || filepath.Clean(link) == string(filepath.Separator) {
		return fmt.Errorf("invalid link path %q", link)
	}

	rootDir, err := os.OpenFile(containerRoot, unix.O_PATH|unix.O_DIRECTORY|unix.O_CLOEXEC, 0)
	if err != nil {
		return fmt.Errorf("failed to open container root: %w", err)
	}
	defer rootDir.Close()

	linkDir := filepath.Dir(link)
	linkDirInRoot, err := securejoin.OpenatInRoot(rootDir, linkDir)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("failed to open link parent in container root: %w", err)
		}
		linkDirInRoot, err = securejoin.MkdirAllHandle(rootDir, linkDir, 0o755)
		if err != nil {
			return fmt.Errorf("failed to create link parent in container root: %w", err)
		}
	}
	defer linkDirInRoot.Close()

	linkName := filepath.Base(link)
	linkDirFD := int(linkDirInRoot.Fd())
	if currentTarget, err := readlinkat(linkDirFD, linkName); err == nil && currentTarget == target {
		log.Debugf("link %s already points to %s", link, target)
		return nil
	} else if err != nil && !errors.Is(err, os.ErrNotExist) && !errors.Is(err, unix.EINVAL) {
		return fmt.Errorf("failed to inspect existing link %q: %w", link, err)
	}

	tmpName := linkName + "-" + uuid.NewString()
	if err := unix.Symlinkat(target, linkDirFD, tmpName); err != nil {
		return fmt.Errorf("failed to create temporary symlink: %w", err)
	}
	if err := unix.Renameat(linkDirFD, tmpName, linkDirFD, linkName); err != nil {
		_ = unix.Unlinkat(linkDirFD, tmpName, 0)
		return fmt.Errorf("failed to replace symlink: %w", err)
	}
	log.Infof("symlinked %s to %s", link, target)
	return nil
}

func readlinkat(dirFD int, name string) (string, error) {
	buffer := make([]byte, 4096)
	n, err := unix.Readlinkat(dirFD, name, buffer)
	if err != nil {
		return "", err
	}
	return string(buffer[:n]), nil
}
