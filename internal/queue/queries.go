package queue

const (
	// CTE for inserting into jobs table and returning the job_id for inserting into job_payloads table
	EnqueueQuery = `
		WITH job_main_insert AS (
			INSERT INTO jobs ( 
				priority, 
				run_at, 
				sort_at,  
				max_attempts, 
				endpoint, 
				idempotency_key
			)
			VALUES (
				@priority, 
				@run_at, 
				@sort_at,  
				@max_attempts, 
				@endpoint, 
				@idempotency_key 
			)
			ON CONFLICT (idempotency_key, endpoint) DO NOTHING
			
			RETURNING job_id
		)
		INSERT INTO job_payloads (job_id, payload)
		SELECT job_id, @payload FROM job_main_insert
		RETURNING job_id
	`

	// CTE for atomicaly claiming a number of jobs, and mark them as running (in-process)
	ClaimQuery = `
		WITH initial_claim AS (
			SELECT
				j.job_id
			FROM jobs j
			WHERE j.state = @waiting_state
			AND j.run_at <= now()
			AND j.attempt_number < j.max_attempts
			ORDER BY j.sort_at ASC, j.job_id ASC
			LIMIT @claim_limit
			FOR UPDATE SKIP LOCKED
		),
		claimed AS (
			UPDATE jobs j
			SET
				state = @running_state,
				lease_deadline = @lease_deadline,
				updated_at = now(),
				attempt_number = j.attempt_number + 1
			FROM initial_claim ic
			WHERE j.job_id = ic.job_id
			RETURNING
				j.job_id,
				j.endpoint,
				j.idempotency_key,
				j.priority,
				j.attempt_number,
				j.max_attempts,
				j.lease_deadline
		),
		attempted AS (
			INSERT INTO attempts (job_id, attempt_number, started_at)
			SELECT job_id, attempt_number, now() from claimed 
		)
		SELECT
			c.job_id,
			c.endpoint,
			c.idempotency_key,
			p.payload,
			c.priority,
			c.attempt_number,
			c.max_attempts,
			c.lease_deadline
		FROM claimed c
		JOIN job_payloads p ON p.job_id = c.job_id;
	`

	// CTE for the sweeper to reclaim jobs that have exceeded their lease deadlines
	ReclaimQuery = `
		WITH initial_sweep AS (
			SELECT job_id
			FROM jobs
			WHERE state = @running_state
			AND lease_deadline <= now()
			ORDER BY lease_deadline ASC
			LIMIT @sweep_limit
			FOR UPDATE SKIP LOCKED
		),
		expired_reclaim AS (
			UPDATE jobs j
			SET
				state = CASE
					WHEN j.attempt_number < j.max_attempts THEN @waiting_state
					ELSE @dead_state
				END,
				updated_at = now(),
				lease_deadline = NULL,
				run_at = CASE
					WHEN j.attempt_number < j.max_attempts THEN now() + INTERVAL '1 minute'
					ELSE j.run_at
				END,
				sort_at = CASE
					WHEN j.attempt_number < j.max_attempts THEN now() + INTERVAL '1 minute'
					ELSE j.sort_at
				END,
				finished_at = CASE
					WHEN j.attempt_number >= j.max_attempts THEN now()
					ELSE NULL
				END
			FROM initial_sweep s
			WHERE j.job_id = s.job_id
			AND j.state = @running_state
			AND j.lease_deadline <= now()
			RETURNING *
		),
		expired_attempts AS (
			UPDATE attempts a
			SET
				finished_at = now(),
				outcome = 'timed_out'
			FROM expired_reclaim er
			WHERE a.job_id = er.job_id
			AND a.attempt_number = er.attempt_number
			AND a.outcome = 'running'
			RETURNING a.job_id
		)
		SELECT job_id, endpoint, idempotency_key
		FROM expired_reclaim
	`

	CleanQuery = `
		WITH clean_batch AS (
			SELECT job_id
			FROM jobs
			WHERE state IN (@successful_state, @dead_state)
			AND finished_at <= now() - @cleanup_age::interval
			ORDER BY finished_at ASC, job_id ASC
			LIMIT @cleanup_limit
			FOR UPDATE SKIP LOCKED
		)
		DELETE FROM jobs j
		USING clean_batch cb
		WHERE j.job_id = cb.job_id
		RETURNING j.job_id, j.endpoint, j.idempotency_key
	`

	WriteBackQuery = `
		WITH writeback_jobs AS (
			UPDATE jobs 
			SET 
				state = @result_state,
				updated_at = now(),
				finished_at = @finished_at
			WHERE job_id = @job_id AND attempt_number = @attempt_number AND state = @running_state
			RETURNING job_id, endpoint, idempotency_key
		)
		UPDATE attempts
		SET
			finished_at = @finished_at,
			outcome = @outcome
		WHERE job_id = @job_id
			AND attempt_number = @attempt_number
			AND outcome = @running_outcome
	`
)
