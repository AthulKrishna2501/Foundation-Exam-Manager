-- 003_exams.sql: Coordinator Hold status + Foundation Exam Management tables

ALTER TABLE coordinator_applications
    ADD COLUMN IF NOT EXISTS on_hold BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS hold_reason TEXT NOT NULL DEFAULT '';

CREATE TABLE IF NOT EXISTS exams (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    batch_id        UUID REFERENCES batches(id) ON DELETE SET NULL,
    batch_name      TEXT NOT NULL,
    exam_type       TEXT NOT NULL CHECK (exam_type IN ('Main', 'Mock', 'Reattempt')),
    exam_date       DATE NOT NULL,
    sheet_name      TEXT NOT NULL UNIQUE,
    target_count    INT NOT NULL DEFAULT 8,
    spreadsheet_url TEXT NOT NULL DEFAULT '',
    status          TEXT NOT NULL DEFAULT 'OPEN' CHECK (status IN ('OPEN', 'PUBLISHED', 'READY_FOR_APPROVAL', 'SHARED', 'COMPLETED')),
    created_by      UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS exam_coordinators (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    exam_id         UUID NOT NULL REFERENCES exams(id) ON DELETE CASCADE,
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    rsvp_status     TEXT NOT NULL DEFAULT 'SELECTED' CHECK (rsvp_status IN ('SELECTED', 'INTERESTED', 'NOT_INTERESTED', 'WAITLIST')),
    access_granted  BOOLEAN NOT NULL DEFAULT FALSE,
    granted_at      TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (exam_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_exams_status ON exams(status);
CREATE INDEX IF NOT EXISTS idx_exam_coords_exam ON exam_coordinators(exam_id);
