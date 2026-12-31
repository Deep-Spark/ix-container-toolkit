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
	"bytes"
	"fmt"
	"io"
	"os"
	"regexp"

	"github.com/pelletier/go-toml"
)

// Toml is a type for the TOML representation of a config.
type Toml struct {
	tree *toml.Tree
}

type options struct {
	configFile string
}

// Option is a functional option for loading TOML config files.
type Option func(*options)

// WithConfigFile sets the config file option.
func WithConfigFile(configFile string) Option {
	return func(o *options) {
		o.configFile = configFile
	}
}

// New creates a new toml tree based on the provided options.
func New(opts ...Option) (*Toml, error) {
	o := &options{}
	for _, opt := range opts {
		opt(o)
	}
	return o.loadConfigToml()
}

func (o options) loadConfigToml() (*Toml, error) {
	filename := o.configFile
	if filename == "" {
		return defaultToml()
	}

	tomlFile, err := os.Open(filename)
	if os.IsNotExist(err) {
		return defaultToml()
	} else if err != nil {
		return nil, fmt.Errorf("failed to load specified config file: %w", err)
	}
	defer tomlFile.Close()

	return loadConfigTomlFrom(tomlFile)
}

func defaultToml() (*Toml, error) {
	cfg, err := GetDefault()
	if err != nil {
		return nil, err
	}
	contents, err := toml.Marshal(cfg)
	if err != nil {
		return nil, err
	}
	return loadConfigTomlFrom(bytes.NewReader(contents))
}

func loadConfigTomlFrom(reader io.Reader) (*Toml, error) {
	tree, err := toml.LoadReader(reader)
	if err != nil {
		return nil, err
	}
	return &Toml{tree: tree}, nil
}

// Config returns the typed config associated with the toml tree.
func (t *Toml) Config() (*Config, error) {
	cfg, err := GetDefault()
	if err != nil {
		return nil, err
	}
	if t != nil {
		if err := t.tree.Unmarshal(cfg); err != nil {
			return nil, fmt.Errorf("failed to unmarshal config: %v", err)
		}
	}
	if err := cfg.assertValid(); err != nil {
		return nil, err
	}
	return cfg, nil
}

// Save writes the config TOML to the specified Writer.
func (t *Toml) Save(w io.Writer) (int64, error) {
	contents, err := t.contents()
	if err != nil {
		return 0, err
	}
	n, err := w.Write(contents)
	return int64(n), err
}

func (t *Toml) contents() ([]byte, error) {
	if t == nil || t.tree == nil {
		return nil, fmt.Errorf("nil config")
	}
	commented := t.commentDefaults()

	buffer := bytes.NewBuffer(nil)
	enc := toml.NewEncoder(buffer).Indentation("")
	if err := enc.Encode(commented.tree); err != nil {
		return nil, fmt.Errorf("invalid config: %v", err)
	}
	return formatComments(buffer.Bytes()), nil
}

// formatComments ensures comments start in column 1 without a following space.
func formatComments(contents []byte) []byte {
	r := regexp.MustCompile(`(\n*)\s*?#\s*(\S.*)`)
	return r.ReplaceAll(contents, []byte("$1#$2"))
}

// commentDefaults comments inactive default values.
func (t *Toml) commentDefaults() *Toml {
	const debugKey = "ix-container-runtime.debug"
	if setTo := t.tree.Get(debugKey); setTo == "/dev/null" || setTo == nil || setTo == "" {
		t.tree.SetWithComment(debugKey, "", true, exampleDebugFilePath)
	}

	commentedDefaults := map[string]any{
		"accept-ix-visible-devices-envvar-when-unprivileged": true,
		"accept-ix-visible-devices-as-volume-mounts":         false,
	}
	for k, v := range commentedDefaults {
		setTo := t.tree.Get(k)
		if setTo == nil || setTo == v {
			t.tree.SetWithComment(k, "", true, v)
		}
	}
	return t
}
