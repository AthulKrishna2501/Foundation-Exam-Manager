-- 005_student_reviews.sql: Automated Student Review Assignment & Evaluation System

CREATE TABLE IF NOT EXISTS student_reviews (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    exam_id         UUID NOT NULL REFERENCES exams(id) ON DELETE CASCADE,
    coordinator_id  UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    student_name    TEXT NOT NULL,
    batch_name      TEXT NOT NULL DEFAULT '',
    meet_link       TEXT NOT NULL DEFAULT '',
    theory_score    INT,
    practical_score INT,
    result          TEXT NOT NULL DEFAULT 'PENDING' CHECK (result IN ('PENDING', 'PASS', 'FAIL')),
    questions_asked TEXT NOT NULL DEFAULT '',
    feedback        TEXT NOT NULL DEFAULT '',
    status          TEXT NOT NULL DEFAULT 'PENDING' CHECK (status IN ('PENDING', 'COMPLETED')),
    evaluated_at    TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (exam_id, student_name)
);

CREATE INDEX IF NOT EXISTS idx_student_reviews_exam ON student_reviews(exam_id);
CREATE INDEX IF NOT EXISTS idx_student_reviews_coord ON student_reviews(coordinator_id);
