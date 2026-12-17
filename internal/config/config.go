package config

import "time"

type Config struct {
	Engine Engine
	API    API
}

type Engine struct {
	ClaimInterval      time.Duration `toml:"claim-interval"`
	ClaimLimit         int           `toml:"claim-limit"`
	LeaseDuration      time.Duration `toml:"lease-duration"`
	ReclaimInterval    time.Duration `toml:"reclaim-interval"`
	CleanupAge         time.Duration `toml:"cleanup-age"`
	CleanupLimit       int           `toml:"cleanup-limit"`
	HandlerTimeout     time.Duration `toml:"handler-timeout"`
	DefaultMaxAttempts int           `toml:"default-max-attempts"`
}

type API struct {
	AllowLocalHosts bool `toml:"allow-local-hosts"`
	AllowAllPorts   bool `toml:"allow-all-ports"`
}

type APIHandlerConfig struct {
	AllowLocalHosts    bool
	DefaultMaxAttempts int
	AllowAllPorts      bool
}

// HandlerConfig builds a point-in-time config view for APIHandler
func (c Config) HandlerConfig() APIHandlerConfig {
	return APIHandlerConfig{
		AllowLocalHosts:    c.API.AllowLocalHosts,
		DefaultMaxAttempts: c.Engine.DefaultMaxAttempts,
		AllowAllPorts:      c.API.AllowAllPorts,
	}
}
