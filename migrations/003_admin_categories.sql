-- ============================================================
-- Migration 003: Admin Category Assignments
-- Super admin assigns Moodle categories to each admin.
-- When admin registers a participant, enrollment uses these
-- pre-assigned categories automatically.
-- ============================================================

CREATE TABLE IF NOT EXISTS admin_category_assignments (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    admin_id     UUID NOT NULL REFERENCES cms_users(id) ON DELETE CASCADE,
    category_id  INTEGER NOT NULL,
    category_name VARCHAR(255) NOT NULL DEFAULT '',
    assigned_by  UUID REFERENCES cms_users(id) ON DELETE SET NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (admin_id, category_id)
);

COMMENT ON TABLE admin_category_assignments IS
  'Moodle categories that each admin is allowed to enroll participants into.';

CREATE INDEX IF NOT EXISTS idx_admin_cat_admin_id ON admin_category_assignments (admin_id);
