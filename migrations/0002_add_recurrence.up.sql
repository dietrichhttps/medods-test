ALTER TABLE tasks ADD COLUMN IF NOT EXISTS recurrence JSONB DEFAULT NULL;

CREATE INDEX IF NOT EXISTS idx_tasks_recurrence ON tasks USING GIN (recurrence);
