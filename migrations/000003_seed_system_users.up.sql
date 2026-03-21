INSERT INTO users (id, email, role, password_hash, is_system, created_at)
VALUES
    ('00000000-0000-0000-0000-000000000001', 'admin@example.com', 'admin', NULL, TRUE, NOW()),
    ('00000000-0000-0000-0000-000000000002', 'user@example.com', 'user', NULL, TRUE, NOW());
