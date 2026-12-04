-- 008_review_recording_and_times.sql: Practical question start/end time and meeting recording link

ALTER TABLE student_reviews
    ADD COLUMN IF NOT EXISTS practical_start_time TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS practical_end_time   TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS recording_link       TEXT NOT NULL DEFAULT '';
