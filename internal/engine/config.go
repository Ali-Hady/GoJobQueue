package engine

import "time"

type EngineConfig struct {
	claimLimit      int
	leaseDuration   time.Duration
	reclaimInterval time.Duration
	cleanupAge      time.Duration
	cleanupLimit    int
	handlerTimeout  time.Duration
}
