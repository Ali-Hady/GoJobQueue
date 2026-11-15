-- +goose Up
ALTER TABLE jobs
DROP CONSTRAINT IF EXISTS check_state;

ALTER TABLE jobs
DROP CONSTRAINT IF EXISTS check_finished_at;

ALTER TABLE jobs
ADD CONSTRAINT check_state
CHECK (state IN ('waiting', 'running', 'succeeded', 'failed', 'pending_retry'));

ALTER TABLE jobs
ADD CONSTRAINT check_finished_at
CHECK ((state IN ('succeeded', 'failed')) = (finished_at IS NOT NULL));

-- +goose Down
ALTER TABLE jobs
DROP CONSTRAINT IF EXISTS check_state;

ALTER TABLE jobs
DROP CONSTRAINT IF EXISTS check_finished_at;

ALTER TABLE jobs
ADD CONSTRAINT check_state
CHECK (state IN ('waiting', 'running', 'succeeded', 'dead'));

ALTER TABLE jobs
ADD CONSTRAINT check_finished_at
CHECK ((state IN ('succeeded', 'dead')) = (finished_at IS NOT NULL));
