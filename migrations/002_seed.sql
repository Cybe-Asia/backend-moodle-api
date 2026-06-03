-- ============================================================
-- Migration 002: Seed Data
-- Default super_admin account
-- Username: superadmin
-- Password: Admin@12345  (bcrypt cost 12 — change immediately after first login)
-- ============================================================

INSERT INTO cms_users (
    id,
    username,
    email,
    password_hash,
    role,
    is_active,
    created_at,
    updated_at
) VALUES (
    gen_random_uuid(),
    'superadmin',
    'superadmin@example.com',
    -- bcrypt hash of 'Admin@12345' at cost 12
    '$2a$12$xl1FVb7MnEpTbDRWhqHPhuCbAx8WnAokpxLKRkh6BF62kK1rBrZhK',
    'super_admin',
    TRUE,
    NOW(),
    NOW()
) ON CONFLICT (username) DO NOTHING;

-- NOTE: Change this password immediately after first login!
-- Generate a new hash with: htpasswd -bnBC 12 "" newpassword | tr -d ':\n'
