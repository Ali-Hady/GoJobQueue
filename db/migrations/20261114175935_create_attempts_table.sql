-- +goose Up
CREATE TABLE attempts (
    job_id UUID NOT NULL,
    attempt_number INTEGER NOT NULL,

    started_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    finished_at TIMESTAMPTZ,

    outcome TEXT NOT NULL DEFAULT 'running',

    dispatcher_response TEXT,
    handler_response TEXT,

    PRIMARY KEY (job_id, attempt_number),

    CONSTRAINT fk_attempt_job
        FOREIGN KEY (job_id)
        REFERENCES jobs(job_id)
        ON DELETE CASCADE,

    CONSTRAINT check_attempt_number
        CHECK (attempt_number >= 1),

    CONSTRAINT check_attempt_outcome
        CHECK (
            outcome IN ('running', 'succeeded', 'failed', 'timed_out')
        ),

    CONSTRAINT check_attempt_finished
        CHECK (
            (outcome = 'running') = (finished_at IS NULL)
        )
);

-- +goose Down
DROP TABLE attempts;