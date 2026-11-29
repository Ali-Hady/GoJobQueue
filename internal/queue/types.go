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
	JobStateSucceeded      JobState = "succeeded"
	JobStateFailed         JobState = "failed"
	JobStatePendingRetry   JobState = "pending_retry"
	AttemptOutcomeSuccess  Outcome  = "succeeded"
	AttemptOutcomeFailed   Outcome  = "failed"
	AttemptOutcomeTimedOut Outcome  = "timed_out"
	AttemptOutcomeRunning  Outcome  = "running"
)

type Job struct {
	ID             uuid.UUID
	State          JobState
	Priority       int
	RunAt          time.Time
	SortAt         time.Time
	LeaseDeadline  time.Time
	AttemptNumber  int
	MaxAttempts    int
	Endpoint       string
	IdempotencyKey string
	CreatedAt      time.Time
	UpdatedAt      time.Time
	Payload        []byte
}

type JobQueue interface {
	Enqueue(ctx context.Context, job Job) (uuid.UUID, error)
	Claim(ctx context.Context, claimLimit int, leaseDeadline time.Time) ([]Job, error)
	WriteBack(ctx context.Context, wbArgs WriteBackArgs) error
	Clean(ctx context.Context, cleanLimit int, cleanupAge time.Duration) ([]Job, error)
	Reclaim(ctx context.Context, sweepLimit int, reclaimInterval time.Duration) ([]uuid.UUID, error)
}

type WriteBackArgs struct {
	JobID              uuid.UUID
	AttemptNumber      int
	ResultState        JobState
	Outcome            Outcome
	DispatcherResponse *string
	HandlerResponse    *string
}
