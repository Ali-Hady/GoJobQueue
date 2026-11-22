package engine

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/Ali-Hady/GoJobQueue/internal/queue"
)

type QueueManager struct {
	queue  queue.JobQueue
	config EngineConfig
	client *http.Client
	logger *slog.Logger
}

func NewQueueManager(q queue.JobQueue, config EngineConfig, logger *slog.Logger) *QueueManager {
	client := &http.Client{
		Timeout: config.handlerTimeout,
	}
	return &QueueManager{
		queue:  q,
		config: config,
		client: client,
		logger: logger,
	}
}

func (qm *QueueManager) Claim(ctx context.Context) error {
	jobs, err := qm.queue.Claim(ctx, qm.config.claimLimit, time.Now().Add(qm.config.leaseDuration))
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
					JobID:         job.ID,
					AttemptNumber: job.AttemptNumber,
					ResultState:   queue.JobStatePendingRetry,
					Outcome:       queue.AttemptOutcomeFailed,
				}

				if dErr.Err != nil {
					wbArgs.DispatcherResponse = dErr.Error()
				} else {
					wbArgs.HandlerResponse = dErr.Error()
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
