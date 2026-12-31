/**
# Copyright (c) 2026, Shanghai Iluvatar CoreX Semiconductor Co., Ltd.
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
# http://www.apache.org/licenses/LICENSE-2.0
**/

package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"tags.cncf.io/container-device-interface/pkg/cdi"
)

const (
	filePathOverrideEnvVar = "IX_CTK_CONFIG_FILE_PATH"
	relativeFilePath       = "ix-container-runtime/config.toml"
	defaultDriverRoot      = "/usr/local/corex"
	// exampleDebugFilePath is used as the commented debug value when file logging is disabled.
	exampleDebugFilePath = "/var/log/ix-container-runtime/ix-container-runtime.log"
)

var errInvalidConfig = errors.New("invalid config value")

// Config represents the contents of the config.toml file for the IX Container Toolkit.
type Config struct {
	AcceptEnvvarUnprivileged       bool          `toml:"accept-ix-visible-devices-envvar-when-unprivileged"`
	AcceptDeviceListAsVolumeMounts bool          `toml:"accept-ix-visible-devices-as-volume-mounts"`
	SupportedDriverCapabilities    string        `toml:"supported-driver-capabilities"`
	DriverRoot                     string        `toml:"driver-root"`
	Ldconfig                       ldconfigPath  `toml:"ldconfig"`
	IXContainerRuntimeConfig       RuntimeConfig `toml:"ix-container-runtime"`
}

// RuntimeConfig stores the config options for the IX Container Runtime.
type RuntimeConfig struct {
	DebugFilePath string      `toml:"debug"`
	LogLevel      string      `toml:"log-level"`
	Runtimes      []string    `toml:"runtimes"`
	Mode          string      `toml:"mode"`
	Modes         modesConfig `toml:"modes"`
}

type modesConfig struct {
	CDI cdiModeConfig `toml:"cdi"`
}

type cdiModeConfig struct {
	SpecDirs           []string `toml:"spec-dirs"`
	DefaultKind        string   `toml:"default-kind"`
	AnnotationPrefixes []string `toml:"annotation-prefixes"`
}

// GetConfigFilePath returns the path to the config file for the configured system.
func GetConfigFilePath() string {
	if override := os.Getenv(filePathOverrideEnvVar); override != "" {
		return override
	}
	return filepath.Join("/etc", relativeFilePath)
}

// GetConfig loads the typed config from the default config file path.
func GetConfig() (*Config, error) {
	cfg, err := New(WithConfigFile(GetConfigFilePath()))
	if err != nil {
		return nil, err
	}
	return cfg.Config()
}

// GetDefault defines the default values for the config.
func GetDefault() (*Config, error) {
	d := Config{
		AcceptEnvvarUnprivileged:    true,
		SupportedDriverCapabilities: "utility,compute,imex",
		DriverRoot:                  defaultDriverRoot,
		Ldconfig:                    getLdConfigPath(),
		IXContainerRuntimeConfig: RuntimeConfig{
			DebugFilePath: "/dev/null",
			LogLevel:      "info",
			Runtimes:      []string{"docker-runc", "runc", "crun"},
			Mode:          "legacy",
			Modes: modesConfig{
				CDI: cdiModeConfig{
					DefaultKind:        "iluvatar.com/gpu",
					AnnotationPrefixes: []string{cdi.AnnotationPrefix},
					SpecDirs:           cdi.DefaultSpecDirs,
				},
			},
		},
	}
	return &d, nil
}

func (c *Config) assertValid() error {
	if err := c.Ldconfig.assertValid(); err != nil {
		return errors.Join(err, errInvalidConfig)
	}
	return nil
}

func (c *Config) GetDriverRoot() string {
	if c != nil && c.DriverRoot != "" {
		return c.DriverRoot
	}
	return defaultDriverRoot
}

// LibraryPath resolves the IXML library path under the configured driver root.
func (c *Config) LibraryPath() string {
	root := defaultDriverRoot
	if c != nil && c.DriverRoot != "" {
		root = c.DriverRoot
	}
	return detectLibraryPath(root)
}

// NormalizeLDConfigPath returns the host ldconfig path without the leading '@'.
func (c *Config) NormalizeLDConfigPath() string {
	return strings.TrimPrefix(string(c.Ldconfig.normalize()), "@")
}

func detectLibraryPath(root string) string {
	candidates := []string{
		filepath.Join(root, "lib64", "libixml.so"),
		filepath.Join(root, "lib", "libixml.so"),
		"/usr/lib64/libixml.so",
		"/usr/lib/aarch64-linux-gnu/libixml.so",
		"/usr/lib/libixml.so",
	}
	for _, path := range candidates {
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	return ""
}

var getLdConfigPath = func() ldconfigPath {
	return ldconfigPath("@/sbin/ldconfig").normalize()
}

type ldconfigPath string

func (p ldconfigPath) assertValid() error {
	if p.isHostRelative() {
		return nil
	}
	return fmt.Errorf("ldconfig value %q is not host-relative (does not start with a '@')", p)
}

func (p ldconfigPath) isHostRelative() bool {
	return strings.HasPrefix(string(p), "@")
}

func (p ldconfigPath) normalize() ldconfigPath {
	if !p.isHostRelative() {
		return p
	}
	path := string(p)
	trimmedPath := strings.TrimSuffix(strings.TrimPrefix(path, "@"), ".real")
	if _, err := os.Stat(trimmedPath + ".real"); err == nil {
		return ldconfigPath("@" + trimmedPath + ".real")
	}
	return ldconfigPath("@" + trimmedPath)
}
