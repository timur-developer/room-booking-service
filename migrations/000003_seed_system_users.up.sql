INSERT INTO users (id, email, role, password_hash, is_system, created_at)
VALUES
    ('00000000-0000-0000-0000-000000000001', 'system-admin@booking.test', 'admin', NULL, TRUE, NOW()),
    ('00000000-0000-0000-0000-000000000002', 'system-user@booking.test', 'user', NULL, TRUE, NOW());
