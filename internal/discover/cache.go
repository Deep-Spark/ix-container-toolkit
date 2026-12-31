/*
 * Copyright (c) 2026, Shanghai Iluvatar CoreX Semiconductor Co., Ltd.
 */

package discover

import "sync"

type cache struct {
	d Discover
	sync.Mutex
	devices []Device
	envVars []EnvVar
	hooks   []Hook
	mounts  []Mount
}

var _ Discover = (*cache)(nil)

// WithCache decorates the specified disoverer with a cache.
func WithCache(d Discover) Discover {
	if d == nil {
		return None{}
	}
	return &cache{d: d}
}

// Devices returns cached devices from the discoverer.
func (c *cache) Devices() ([]Device, error) {
	c.Lock()
	defer c.Unlock()

	if c.devices == nil {
		devices, err := c.d.Devices()
		if err != nil {
			return nil, err
		}
		c.devices = devices
	}
	return c.devices, nil
}

// EnvVars returns cached env vars from the discoverer.
func (c *cache) EnvVars() ([]EnvVar, error) {
	c.Lock()
	defer c.Unlock()

	if c.envVars == nil {
		envVars, err := c.d.EnvVars()
		if err != nil {
			return nil, err
		}
		c.envVars = envVars
	}
	return c.envVars, nil
}

// Hooks returns cached hooks from the discoverer.
func (c *cache) Hooks() ([]Hook, error) {
	c.Lock()
	defer c.Unlock()

	if c.hooks == nil {
		hooks, err := c.d.Hooks()
		if err != nil {
			return nil, err
		}
		c.hooks = hooks
	}
	return c.hooks, nil
}

// Mounts returns cached mounts from the discoverer.
func (c *cache) Mounts() ([]Mount, error) {
	c.Lock()
	defer c.Unlock()

	if c.mounts == nil {
		mounts, err := c.d.Mounts()
		if err != nil {
			return nil, err
		}
		c.mounts = mounts
	}
	return c.mounts, nil
}
