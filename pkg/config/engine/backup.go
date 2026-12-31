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

package engine

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

// BackupExistingFiles copies each existing regular file to
// path.iluvatar-backup-YYYYMMDDTHHMMSS. Missing paths are skipped.
// Duplicate paths are backed up once.
func BackupExistingFiles(paths ...string) ([]string, error) {
	seen := make(map[string]struct{}, len(paths))
	var backups []string
	for _, path := range paths {
		if path == "" || path == SaveToSTDOUT {
			continue
		}
		if _, ok := seen[path]; ok {
			continue
		}
		seen[path] = struct{}{}

		info, err := os.Stat(path)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return backups, fmt.Errorf("stat %q: %w", path, err)
		}
		if !info.Mode().IsRegular() {
			continue
		}

		backupPath := backupPathFor(path, time.Now())
		if err := copyFile(path, backupPath); err != nil {
			return backups, err
		}
		backups = append(backups, backupPath)
	}
	return backups, nil
}

func backupPathFor(path string, now time.Time) string {
	return fmt.Sprintf("%s.iluvatar-backup-%s", path, now.Format("20060102T150405"))
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("open %q: %w", src, err)
	}
	defer in.Close()

	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return fmt.Errorf("mkdir for backup %q: %w", dst, err)
	}

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	if err != nil {
		return fmt.Errorf("create backup %q: %w", dst, err)
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		return fmt.Errorf("copy to backup %q: %w", dst, err)
	}
	if info, err := in.Stat(); err == nil {
		_ = os.Chmod(dst, info.Mode().Perm())
	}
	return nil
}
