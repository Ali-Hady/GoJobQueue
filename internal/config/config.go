package config

import "time"

type Config struct {
	Engine Engine
}

type Engine struct {
	ClaimInterval      time.Duration
	ClaimLimit         int
	LeaseDuration      time.Duration
	ReclaimInterval    time.Duration
	CleanupAge         time.Duration
	CleanupLimit       int
	HandlerTimeout     time.Duration
	DefaultMaxAttempts int
}
