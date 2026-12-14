package engine

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/Ali-Hady/GoJobQueue/internal/config"
	"github.com/Ali-Hady/GoJobQueue/internal/queue"
)

type QueueManager struct {
	queue  queue.JobQueue
	config config.Engine
	client *http.Client
	logger *slog.Logger
}

func NewQueueManager(q queue.JobQueue, config config.Engine, logger *slog.Logger) *QueueManager {
	client := &http.Client{
		Timeout: config.HandlerTimeout,
	}

	logger.Info("Queue Manager Configs", "claim-interval", config.ClaimInterval)

	return &QueueManager{
		queue:  q,
		config: config,
		client: client,
		logger: logger,
	}
}

func (qm *QueueManager) Claim(ctx context.Context) error {
	jobs, err := qm.queue.Claim(ctx, qm.config.ClaimLimit, time.Now().Add(qm.config.LeaseDuration))
	if err != nil {
		return err
	}

	for i := range jobs {
		job := jobs[i]
		dispatcher := NewDispatcher(job, qm.client)
		go func() {
			err := dispatcher.Dispatch(ctx)
			var dErr *DispatcherError
			if errors.As(err, &dErr) {

				wbArgs := queue.WriteBackArgs{
					JobID:              job.ID,
					AttemptNumber:      job.AttemptNumber,
					ResultState:        queue.JobStatePendingRetry,
					Outcome:            queue.AttemptOutcomeFailed,
					DispatcherResponse: nil,
					HandlerResponse:    nil,
				}

				if dErr.Err != nil {
					e := dErr.Err.Error()
					wbArgs.DispatcherResponse = &e
				} else {
					e := dErr.Error()
					wbArgs.HandlerResponse = &e
				}

				err := qm.queue.WriteBack(ctx, wbArgs)
				if err != nil {
					qm.logger.Error(
						"Failed to write back job failure",
						"job_id", job.ID,
						"attempt_number", job.AttemptNumber,
						"error", err,
					)
				}
			}
		}()
	}

	return nil
}

func (qm *QueueManager) Run(ctx context.Context) error {
	ti := qm.config.ClaimInterval
	qm.logger.Info("Queue manager started", "claim_interval", ti.String(), "claim_limit", qm.config.ClaimLimit, "lease_duration", qm.config.LeaseDuration.String())
	tck := time.NewTicker(ti)
	defer tck.Stop()

	for {
		select {
		case <-tck.C:
			if err := qm.Claim(ctx); err != nil {
				return err
			}
		case <-ctx.Done():
			return nil
		}
	}
}
