package engine

import (
	"bytes"
	"errors"
	"net/http"
	"time"

	"github.com/Ali-Hady/GoJobQueue/internal/queue"
)

type Dispatcher struct {
	job    queue.Job
	queue  queue.JobQueue
	client http.Client
}

func (d *Dispatcher) Dispatch() error {
	req, err := http.NewRequest("POST", d.job.Endpoint, bytes.NewReader(d.job.Payload))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Job-ID", d.job.ID.String())
	req.Header.Set("Job-Idempotency-Key", d.job.IdempotencyKey)
	req.Header.Set("Job-Endpoint", d.job.Endpoint)

	resp, err := d.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return errors.New("failed to dispatch job: " + resp.Status)
	}

	return nil
}

func StartDispatcher(job queue.Job, queue queue.JobQueue) error {
	d := &Dispatcher{
		job:    job,
		queue:  queue,
		client: http.Client{Timeout: time.Second * 20},
	}

	return d.Dispatch()
}
