package queue

import (
	"time"
	"uuid"
)

type JobState string

const (
	JobStateWaiting  JobState = "waiting"
	JobStateRunning  JobState = "running"
	JobStateFinished JobState = "finished"
	JobStateDead     JobState = "dead"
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
	Enqueue(job Job) error
	Claim() ([]Job, error)
	Clean() error
	Reclaim() error
}
