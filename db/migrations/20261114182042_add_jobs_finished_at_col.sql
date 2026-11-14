-- +goose Up
ALTER TABLE jobs
ADD COLUMN finished_at timestamptz;

ALTER TABLE jobs
ADD CONSTRAINT check_finished_at
CHECK (
    (state IN ('succeeded', 'dead')) = (finished_at IS NOT NULL)
);

-- +goose Down
ALTER TABLE jobs
DROP CONSTRAINT check_finished_at;

ALTER TABLE jobs
DROP COLUMN finished_at;
