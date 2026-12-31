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

package cudacompat

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	securejoin "github.com/cyphar/filepath-securejoin"
)

type root struct {
	path string
}

func newRoot(path string) (*root, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%q is not a directory", path)
	}
	return &root{path: path}, nil
}

func (r root) Close() error { return nil }

func (r root) Name() string { return r.path }

func (r root) MkdirAll(path string, mode os.FileMode) error {
	joined, err := securejoin.SecureJoin(r.path, path)
	if err != nil {
		return err
	}
	return os.MkdirAll(joined, mode)
}

func (r root) Create(path string) (*os.File, error) {
	joined, err := securejoin.SecureJoin(r.path, path)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(joined), 0o755); err != nil {
		return nil, err
	}
	return os.OpenFile(joined, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o666)
}

func (r root) Open(path string) (*os.File, error) {
	joined, err := securejoin.SecureJoin(r.path, path)
	if err != nil {
		return nil, err
	}
	return os.Open(joined)
}

func (r root) hasPath(path string) bool {
	joined, err := securejoin.SecureJoin(r.path, path)
	if err != nil {
		return false
	}
	_, err = os.Lstat(joined)
	return err == nil
}

func (r root) globFiles(pattern string) ([]string, error) {
	pattern = filepath.Clean(pattern)
	dir := filepath.Dir(pattern)
	basePattern := filepath.Base(pattern)

	joinedDir, err := securejoin.SecureJoin(r.path, dir)
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(joinedDir)
	if err != nil {
		return nil, err
	}

	var files []string
	for _, entry := range entries {
		if match, err := filepath.Match(basePattern, entry.Name()); err != nil || !match {
			continue
		}
		info, err := entry.Info()
		if err != nil || info.IsDir() || info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			continue
		}
		relDir := "/" + strings.TrimPrefix(filepath.Clean(dir), "/")
		files = append(files, filepath.Join(relDir, entry.Name()))
	}
	sort.Strings(files)
	return files, nil
}
