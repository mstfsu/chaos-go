package chaos

import (
	"sync"
	"time"
)

type Config struct {
	mu           sync.RWMutex
	Enabled      bool
	LatencyMinMs int
	LatencyMaxMs int
	ErrorRate    float64
}

func NewConfig() *Config {
	return &Config{
		Enabled:      false,
		LatencyMinMs: 100,
		LatencyMaxMs: 1000,
		ErrorRate:    0.0,
	}
}

func (c *Config) IsEnabled() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.Enabled
}

func (c *Config) SetEnabled(enabled bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Enabled = enabled
}

func (c *Config) GetLatencyRange() (min, max time.Duration) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return time.Duration(c.LatencyMinMs) * time.Millisecond,
		time.Duration(c.LatencyMaxMs) * time.Millisecond
}

func (c *Config) GetErrorRate() float64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.ErrorRate
}

func (c *Config) Update(latencyMin, latencyMax int, errorRate float64) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if latencyMin < 0 {
		latencyMin = 0
	}
	if latencyMax < latencyMin {
		latencyMax = latencyMin
	}
	if errorRate < 0.0 {
		errorRate = 0.0
	}
	if errorRate > 1.0 {
		errorRate = 1.0
	}

	c.LatencyMinMs = latencyMin
	c.LatencyMaxMs = latencyMax
	c.ErrorRate = errorRate
}

func (c *Config) Snapshot() Config {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return Config{
		Enabled:      c.Enabled,
		LatencyMinMs: c.LatencyMinMs,
		LatencyMaxMs: c.LatencyMaxMs,
		ErrorRate:    c.ErrorRate,
	}
}
