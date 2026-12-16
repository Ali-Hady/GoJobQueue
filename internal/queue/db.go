package queue

import (
	"context"
	"errors"
	"net"
	"net/url"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"fmt"
	"os"
)

type PostgresDB struct {
	Pool *pgxpool.Pool
}

func NewPostgresDB() *PostgresDB {

	u := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(os.Getenv("POSTGRES_USER"), os.Getenv("POSTGRES_PASSWORD")),
		Host:   net.JoinHostPort(os.Getenv("POSTGRES_HOST"), os.Getenv("POSTGRES_PORT")),
		Path:   os.Getenv("POSTGRES_DB"),
	}

	dbpool, err := pgxpool.New(context.Background(), u.String())
	if err != nil {
		fmt.Printf("Unable to connect to database: %v\n", err)
		os.Exit(1)
	}

	return &PostgresDB{
		Pool: dbpool,
	}
}

func (db *PostgresDB) Enqueue(ctx context.Context, job Job) (uuid.UUID, error) {
	args := pgx.NamedArgs{
		"priority":        job.Priority,
		"run_at":          job.RunAt,
		"sort_at":         job.SortAt,
		"max_attempts":    job.MaxAttempts,
		"endpoint":        job.Endpoint,
		"idempotency_key": job.IdempotencyKey,
		"payload":         job.Payload,
	}

	var jobID uuid.UUID
	err := db.Pool.QueryRow(ctx, EnqueueQuery, args).Scan(&jobID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return uuid.Nil(), ErrDuplicateJob
		}

		return uuid.Nil(), err
	}

	return jobID, nil
}

func (db *PostgresDB) Claim(ctx context.Context, claimLimit int, leaseDeadline time.Time) ([]Job, error) {
	args := pgx.NamedArgs{
		"waiting_state":  JobStateWaiting,
		"running_state":  JobStateRunning,
		"claim_limit":    claimLimit,
		"lease_deadline": leaseDeadline,
	}

	rows, err := db.Pool.Query(ctx, ClaimQuery, args)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	res := make([]Job, 0, claimLimit)
	for rows.Next() {
		job := Job{}
		err := rows.Scan(
			&job.ID,
			&job.Endpoint,
			&job.IdempotencyKey,
			&job.Payload,
			&job.Priority,
			&job.AttemptNumber,
			&job.MaxAttempts,
			&job.LeaseDeadline,
		)

		if err != nil {
			return nil, err
		}

		res = append(res, job)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return res, nil
}

func (db *PostgresDB) Reclaim(ctx context.Context, sweepLimit int, reclaimInterval time.Duration) ([]uuid.UUID, error) {
	args := pgx.NamedArgs{
		"running_state":       JobStateRunning,
		"waiting_state":       JobStateWaiting,
		"pending_retry_state": JobStatePendingRetry,
		"failed_state":        JobStateFailed,
		"timeout_outcome":     AttemptOutcomeTimedOut,
		"running_outcome":     AttemptOutcomeRunning,
		"sweep_limit":         sweepLimit,
		"reclaim_interval":    reclaimInterval.String(),
	}

	rows, err := db.Pool.Query(ctx, ReclaimQuery, args)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	res := make([]uuid.UUID, 0, sweepLimit)
	for rows.Next() {
		var jobID uuid.UUID
		err := rows.Scan(&jobID)
		if err != nil {
			return nil, err
		}
		res = append(res, jobID)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return res, nil
}

func (db *PostgresDB) Clean(ctx context.Context, cleanLimit int, age time.Duration) ([]Job, error) {
	args := pgx.NamedArgs{
		"successful_state": JobStateSucceeded,
		"failed_state":     JobStateFailed,
		"cleanup_age":      age.String(),
		"cleanup_limit":    cleanLimit,
	}

	rows, err := db.Pool.Query(ctx, CleanQuery, args)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	res := make([]Job, 0, cleanLimit)
	for rows.Next() {
		job := Job{}
		err := rows.Scan(
			&job.ID,
			&job.Endpoint,
			&job.IdempotencyKey,
		)
		if err != nil {
			return nil, err
		}
		res = append(res, job)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return res, nil
}

func (db *PostgresDB) WriteBack(ctx context.Context, wbArgs WriteBackArgs) error {
	args := pgx.NamedArgs{
		"job_id":              wbArgs.JobID,
		"attempt_number":      wbArgs.AttemptNumber,
		"result_state":        wbArgs.ResultState,
		"outcome":             wbArgs.Outcome,
		"running_state":       JobStateRunning,
		"running_outcome":     AttemptOutcomeRunning,
		"dispatcher_response": wbArgs.DispatcherResponse,
		"handler_response":    wbArgs.HandlerResponse,
		"successful_state":    JobStateSucceeded,
		"pending_retry_state": JobStatePendingRetry,
	}

	res, err := db.Pool.Exec(ctx, WriteBackQuery, args)
	if err != nil {
		return err
	}

	if res.RowsAffected() == 0 {
		return StaleWriteBackErr
	}

	return nil
}

func (db *PostgresDB) Close() {
	db.Pool.Close()
}
