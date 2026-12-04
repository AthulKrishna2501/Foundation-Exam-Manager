-- 004_allocation.sql: First-come-first-served slot allocation & FULLY_STAFFED status

ALTER TABLE exam_coordinators
    ADD COLUMN IF NOT EXISTS slot_order INT NOT NULL DEFAULT 0;

ALTER TABLE exams
    DROP CONSTRAINT IF EXISTS exams_status_check;

ALTER TABLE exams
    ADD CONSTRAINT exams_status_check
    CHECK (status IN ('OPEN', 'PUBLISHED', 'READY_FOR_APPROVAL', 'FULLY_STAFFED', 'SHARED', 'COMPLETED'));
