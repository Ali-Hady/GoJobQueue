package queue

import (
	"context"
	"time"
	"uuid"
)

type JobState string
type Outcome string

const (
	JobStateWaiting        JobState = "waiting"
	JobStateRunning        JobState = "running"
	JobStateFinished       JobState = "succeeded"
	JobStateFailed         JobState = "failed"
	JobStatePendingRetry   JobState = "pending_retry"
	AttemptOutcomeSuccess  Outcome  = "succeeded"
	AttemptOutcomeFailed   Outcome  = "failed"
	AttemptOutcomeTimedOut Outcome  = "timed_out"
	AttemptOutcomeRunning  Outcome  = "running"
)

type Job struct {
	ID              uuid.UUID
	State           JobState
	Priority        int
	Run_at          time.Time
	Sort_at         time.Time
	Lease_deadline  time.Time
	Attempt_number  int
	Max_attempts    int
	Endpoint        string
	Idempotency_key string
	Created_at      time.Time
	Updated_at      time.Time
	Payload         []byte
}

type JobQueue interface {
	Enqueue(ctx context.Context, job Job) (uuid.UUID, error)
	Claim(ctx context.Context, claimLimit int, leaseDeadline time.Time) ([]Job, error)
	WriteBack(ctx context.Context, wbArgs WriteBackArgs) error
	Clean(ctx context.Context, cleanLimit int, cleanupAge time.Duration) ([]Job, error)
	Reclaim(ctx context.Context, sweepLimit int, reclaimInterval time.Duration) ([]uuid.UUID, error)
}

type WriteBackArgs struct {
	JobID         uuid.UUID
	AttemptNumber int
	ResultState   JobState
	Outcome       Outcome
}
