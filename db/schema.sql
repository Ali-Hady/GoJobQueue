CREATE TABLE jobs (
    job_id UUID PRIMARY KEY DEFAULT uuidv7(),
    state TEXT NOT NULL DEFAULT 'waiting',
    priority INTEGER NOT NULL DEFAULT 3,
    run_at timestamptz NOT NULL DEFAULT now(),
    sort_at timestamptz NOT NULL,
    lease_deadline timestamptz,
    attempt_number INTEGER NOT NULL DEFAULT 0,
    max_attempts INTEGER NOT NULL DEFAULT 7,
    endpoint TEXT NOT NULL,
    idempotency_key TEXT,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT check_state CHECK (state IN ('running', 'waiting', 'succeeded', 'dead')),
    CONSTRAINT check_priority
        CHECK (priority <= 3 AND priority >= 1),
    CONSTRAINT check_attempt_num CHECK ( attempt_number <= max_attempts ),
    CONSTRAINT check_max_attempts CHECK ( max_attempts >= 1 AND max_attempts <= 10),
    CONSTRAINT check_running_lease CHECK ( (state = 'running') = (lease_deadline IS NOT NULL) ),
    CONSTRAINT check_sort_at_run_at CHECK ( sort_at >= run_at ),
    CONSTRAINT unique_idempotency_endpoint UNIQUE (idempotency_key, endpoint)
);

CREATE INDEX idx_claim ON jobs (sort_at, job_id) WHERE state = 'waiting';
CREATE INDEX idx_sweep ON jobs (lease_deadline) WHERE state = 'running';

CREATE TABLE job_payloads (
    job_id UUID PRIMARY KEY,
    payload jsonb NOT NULL,

    CONSTRAINT fk_payload_job FOREIGN KEY (job_id) REFERENCES jobs(job_id) ON DELETE CASCADE
);

/*
CREATE TABLE attempts (
    job_id uuid,
    attempt_number INTEGER NOT NULL DEFAULT 0,
    started_at timestamptz NOT NULL DEFAULT now(),
    finished_at timestamptz,
    dispatcher_response TEXT,
    handler_response TEXT,

    PRIMARY KEY (job_id, attempt_number),
    CONSTRAINT fk_attempt_job
        FOREIGN KEY (job_id) REFERENCES jobs(job_id) ON DELETE CASCADE
);
 */