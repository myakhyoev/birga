-- The indexes and constraints go with the columns.
ALTER TABLE activity_completions
    DROP COLUMN IF EXISTS rating,
    DROP COLUMN IF EXISTS rated_at;
