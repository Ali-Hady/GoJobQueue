package config

import "time"

type Config struct {
	Engine Engine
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
