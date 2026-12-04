-- 006_soft_delete.sql: Soft delete support for exams

ALTER TABLE exams
    ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ;

ALTER TABLE exams
    DROP CONSTRAINT IF EXISTS exams_sheet_name_key;

CREATE UNIQUE INDEX IF NOT EXISTS exams_sheet_name_active_idx
    ON exams (sheet_name)
    WHERE deleted_at IS NULL;
