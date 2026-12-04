-- 002_seed.sql: Default active batches

INSERT INTO batches (batch_name, is_active) VALUES
    ('FP135', TRUE),
    ('FP136', TRUE),
    ('FP137', TRUE),
    ('FP138', TRUE),
    ('BCK204', TRUE),
    ('BCK223', TRUE),
    ('BCK234', TRUE),
    ('BCK316', TRUE),
    ('BCK323', TRUE),
    ('BCK327', TRUE),
    ('BCK406', TRUE),
    ('BCR63', TRUE),
    ('BCR313', TRUE),
    ('BCT220', TRUE)
ON CONFLICT (batch_name) DO NOTHING;
