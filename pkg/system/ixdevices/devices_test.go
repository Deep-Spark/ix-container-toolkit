/**
# Copyright (c) 2026, Shanghai Iluvatar CoreX Semiconductor Co., Ltd.
# All Rights Reserved.
**/

package ixdevices

import (
	"os"
	"path/filepath"
	"testing"

	"gitee.com/deep-spark/ix-container-runtime/internal/logger"
)

type recordingMknod struct {
	path  string
	major int
	minor int
	calls int
}

func (r *recordingMknod) Mknod(path string, major, minor int) error {
	r.calls++
	r.path = path
	r.major = major
	r.minor = minor
	return nil
}

func TestCreateControlDevices(t *testing.T) {
	root := t.TempDir()
	proc := filepath.Join(root, "devices")
	content := "Character devices:\n  1 mem\n195 itrctl\n200 iluvatar\n"
	if err := os.WriteFile(proc, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	rec := &recordingMknod{}
	devRoot := filepath.Join(root, "host")
	d, err := New(
		WithLogger(&logger.NullLogger{}),
		WithDevRoot(devRoot),
		WithDevicesPath(proc),
		WithMknoder(rec),
	)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.CreateControlDevices(); err != nil {
		t.Fatal(err)
	}
	if rec.calls != 1 {
		t.Fatalf("mknod calls: got %d want 1", rec.calls)
	}
	wantPath := filepath.Join(devRoot, "dev", ControlDevice)
	if rec.path != wantPath {
		t.Fatalf("path: got %q want %q", rec.path, wantPath)
	}
	if rec.major != 195 || rec.minor != ControlDeviceMinor {
		t.Fatalf("got major/minor %d/%d want 195/%d", rec.major, rec.minor, ControlDeviceMinor)
	}
}

func TestCreateControlDevicesMissingProcEntry(t *testing.T) {
	root := t.TempDir()
	proc := filepath.Join(root, "devices")
	if err := os.WriteFile(proc, []byte("Character devices:\n  1 mem\n"), 0644); err != nil {
		t.Fatal(err)
	}
	d, err := New(
		WithLogger(&logger.NullLogger{}),
		WithDevRoot(root),
		WithDevicesPath(proc),
		WithMknoder(&recordingMknod{}),
	)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.CreateControlDevices(); err == nil {
		t.Fatal("expected error when itrctl is missing from /proc/devices")
	}
}
