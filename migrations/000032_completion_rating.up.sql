-- The caregiver's star rating of the activity they just finished: 1 to 5 in half-star steps.
-- It replaces the written reflection in the app; the note column and the saved notes stay.
ALTER TABLE activity_completions
    ADD COLUMN IF NOT EXISTS rating   NUMERIC(2, 1),
    ADD COLUMN IF NOT EXISTS rated_at TIMESTAMPTZ;

ALTER TABLE activity_completions
    ADD CONSTRAINT activity_completions_rating_chk
        CHECK (rating BETWEEN 1 AND 5 AND rating * 2 = TRUNC(rating * 2)),
    ADD CONSTRAINT activity_completions_rated_at_chk
        CHECK ((rating IS NULL) = (rated_at IS NULL));

-- The admin's list of ratings, newest first, and the average per activity.
CREATE INDEX IF NOT EXISTS activity_completions_rated_at_idx
    ON activity_completions (rated_at DESC) WHERE rating IS NOT NULL;
CREATE INDEX IF NOT EXISTS activity_completions_activity_rating_idx
    ON activity_completions (activity_id) INCLUDE (rating) WHERE rating IS NOT NULL;
