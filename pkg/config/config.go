// Package config implements 12-factor configuration loading:
// environment variables with the AES_<SERVICE>_ prefix take precedence,
// with an optional YAML file as fallback.
//
// Platform-wide keys (config.New("")) include schema_registry_url
// (AES_SCHEMA_REGISTRY_URL) for Confluent Schema Registry (ADR-002).
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Well-known configuration keys shared across services.
const (
	KeySchemaRegistryURL = "schema_registry_url"
)

// Config reads configuration values by key. Lookup order:
// 1. env var AES_<PREFIX>_<KEY>, 2. file value, 3. provided default.
type Config struct {
	prefix string
	file   map[string]string
}

// Option customizes config loading.
type Option func(*Config)

// WithFile adds a YAML file as a fallback source. A missing file is
// silently ignored so the same binary runs with or without it.
func WithFile(path string) Option {
	return func(c *Config) {
		data, err := os.ReadFile(path) // #nosec G304 -- path comes from operator config
		if err != nil {
			return
		}
		raw := map[string]any{}
		if err := yaml.Unmarshal(data, &raw); err != nil {
			return
		}
		for k, v := range raw {
			c.file[strings.ToLower(k)] = fmt.Sprintf("%v", v)
		}
	}
}

// New creates a Config for a service. The prefix is upper-cased into the
// env var namespace: New("gateway") reads AES_GATEWAY_* variables and
// New("") reads platform-wide AES_* variables.
func New(service string, opts ...Option) *Config {
	prefix := "AES_"
	if service != "" {
		prefix = "AES_" + strings.ToUpper(service) + "_"
	}
	c := &Config{
		prefix: prefix,
		file:   map[string]string{},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

func (c *Config) lookup(key string) (string, bool) {
	if v, ok := os.LookupEnv(c.prefix + strings.ToUpper(key)); ok {
		return v, true
	}
	if v, ok := c.file[strings.ToLower(key)]; ok {
		return v, true
	}
	return "", false
}

// String returns the value for key or def if unset.
func (c *Config) String(key, def string) string {
	if v, ok := c.lookup(key); ok {
		return v
	}
	return def
}

// Int returns the integer value for key or def if unset or unparsable.
func (c *Config) Int(key string, def int) int {
	if v, ok := c.lookup(key); ok {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

// Bool returns the boolean value for key or def if unset or unparsable.
func (c *Config) Bool(key string, def bool) bool {
	if v, ok := c.lookup(key); ok {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return def
}

// Float returns the float value for key or def if unset or unparsable.
func (c *Config) Float(key string, def float64) float64 {
	if v, ok := c.lookup(key); ok {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
	}
	return def
}

// Duration returns the duration value (Go syntax, e.g. "5m") for key
// or def if unset or unparsable.
func (c *Config) Duration(key string, def time.Duration) time.Duration {
	if v, ok := c.lookup(key); ok {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return def
}

// Require returns an error listing all keys that have no value from any
// source. Call it at service startup for fail-fast behavior.
func (c *Config) Require(keys ...string) error {
	var missing []string
	for _, k := range keys {
		if _, ok := c.lookup(k); !ok {
			missing = append(missing, c.prefix+strings.ToUpper(k))
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("missing required config: %s", strings.Join(missing, ", "))
	}
	return nil
}
