-- Removes the 21 activities of the up migration (plan days and completions of them go with them)
-- and narrows the checks again: other content by 'arabboy' becomes 'admin', and other activities
-- above age 6 are cut to it. The Emotions goal stays.
DELETE FROM child_day_extras WHERE activity_id::text LIKE 'a7abb000-0000-4000-8000-0000000000%';
DELETE FROM activities WHERE id::text LIKE 'a7abb000-0000-4000-8000-0000000000%';

UPDATE activities SET source = 'admin' WHERE source = 'arabboy';
UPDATE articles SET source = 'admin' WHERE source = 'arabboy';
UPDATE posts SET source = 'admin' WHERE source = 'arabboy';
UPDATE activities SET min_age = LEAST(min_age, 6), max_age = 6 WHERE max_age > 6;

ALTER TABLE activities DROP CONSTRAINT activities_age_range_chk,
    ADD CONSTRAINT activities_age_range_chk CHECK (min_age >= 2 AND max_age <= 6 AND min_age <= max_age);
ALTER TABLE activities DROP CONSTRAINT activities_source_chk,
    ADD CONSTRAINT activities_source_chk CHECK (source IN ('test', 'admin', 'harvard', 'ai'));
ALTER TABLE articles DROP CONSTRAINT articles_source_chk,
    ADD CONSTRAINT articles_source_chk CHECK (source IN ('test', 'admin', 'harvard', 'ai'));
ALTER TABLE posts DROP CONSTRAINT posts_source_chk,
    ADD CONSTRAINT posts_source_chk CHECK (source IN ('test', 'admin', 'harvard', 'ai'));
