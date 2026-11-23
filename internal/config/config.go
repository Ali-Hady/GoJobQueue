package config

import "time"

type Engine struct {
	ClaimLimit         int
	LeaseDuration      time.Duration
	ReclaimInterval    time.Duration
	CleanupAge         time.Duration
	CleanupLimit       int
	HandlerTimeout     time.Duration
	DefaultMaxAttempts int
}
