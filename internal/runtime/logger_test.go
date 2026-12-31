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

package runtime

import (
	"io"
	"path/filepath"
	"testing"

	"github.com/sirupsen/logrus"
)

func TestLoggerUpdateDevNullDiscards(t *testing.T) {
	l := NewLogger()
	l.Update("/dev/null", "info", nil)

	ll, ok := l.Interface.(*logrus.Logger)
	if !ok {
		t.Fatalf("expected *logrus.Logger, got %T", l.Interface)
	}
	if ll.Level != logrus.InfoLevel {
		t.Fatalf("level: got %v", ll.Level)
	}
	if ll.Out != io.Discard {
		t.Fatalf("output: want io.Discard, got %T", ll.Out)
	}
	if len(l.logFiles) != 0 {
		t.Fatalf("logFiles: got %d, want 0", len(l.logFiles))
	}
}

func TestLoggerUpdateDebugFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "runtime.log")

	l := NewLogger()
	l.Update(path, "debug", nil)
	defer l.Reset()

	ll, ok := l.Interface.(*logrus.Logger)
	if !ok {
		t.Fatalf("expected *logrus.Logger, got %T", l.Interface)
	}
	if ll.Level != logrus.DebugLevel {
		t.Fatalf("level: got %v", ll.Level)
	}
	if !ll.ReportCaller {
		t.Fatal("expected ReportCaller at debug")
	}
	if len(l.logFiles) != 1 {
		t.Fatalf("logFiles: got %d, want 1", len(l.logFiles))
	}

	l.Infof("hello")
	info, err := filepath.Glob(path)
	if err != nil || len(info) != 1 {
		t.Fatalf("log file missing: %v", err)
	}
}

func TestLoggerParseDebugFlag(t *testing.T) {
	l := NewLogger()
	l.Update("/dev/null", "info", []string{"ix-container-runtime", "--debug"})
	ll := l.Interface.(*logrus.Logger)
	if ll.Level != logrus.DebugLevel {
		t.Fatalf("level: got %v, want debug", ll.Level)
	}
}
