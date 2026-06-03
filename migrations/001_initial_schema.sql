-- ============================================================
-- CMS Admin Panel — Moodle Integration
-- Migration 001: Initial Schema
-- ============================================================

-- Enable UUID generation
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- ============================================================
-- ENUM TYPES
-- ============================================================

CREATE TYPE user_role AS ENUM ('admin', 'super_admin');

CREATE TYPE enrollment_status AS ENUM ('active', 'expired', 'suspended', 'pending');

-- ============================================================
-- TABLE: cms_users
-- Admin panel users (NOT Moodle users)
-- ============================================================
CREATE TABLE IF NOT EXISTS cms_users (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username        VARCHAR(100) NOT NULL UNIQUE,
    email           VARCHAR(255) NOT NULL UNIQUE,
    password_hash   TEXT NOT NULL,
    role            user_role NOT NULL DEFAULT 'admin',
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    created_by      UUID REFERENCES cms_users(id) ON DELETE SET NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_login_at   TIMESTAMPTZ
);

COMMENT ON TABLE cms_users IS 'CMS admin panel users. Roles: admin (limited) or super_admin (full access).';
COMMENT ON COLUMN cms_users.password_hash IS 'bcrypt hashed password (cost 12)';
COMMENT ON COLUMN cms_users.created_by IS 'Which super_admin created this account';

-- ============================================================
-- TABLE: moodle_config
-- Moodle Web Services connection settings
-- Only ONE active row allowed at a time
-- ============================================================
CREATE TABLE IF NOT EXISTS moodle_config (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    base_url        TEXT NOT NULL,
    ws_token        TEXT NOT NULL,   -- AES-256-GCM encrypted, base64 encoded
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    updated_by      UUID REFERENCES cms_users(id) ON DELETE SET NULL,
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

COMMENT ON TABLE moodle_config IS 'Moodle WS connection settings. Only one active row at a time.';
COMMENT ON COLUMN moodle_config.ws_token IS 'AES-256-GCM encrypted Moodle WS token. Never returned to frontend.';

-- Enforce only one active row
CREATE UNIQUE INDEX IF NOT EXISTS moodle_config_one_active
    ON moodle_config (is_active)
    WHERE is_active = TRUE;

-- ============================================================
-- TABLE: participants
-- Moodle users registered through this CMS
-- ============================================================
CREATE TABLE IF NOT EXISTS participants (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    moodle_user_id  INTEGER NOT NULL UNIQUE,   -- ID returned by Moodle after user creation
    username        VARCHAR(100) NOT NULL,
    firstname       VARCHAR(100) NOT NULL,
    lastname        VARCHAR(100) NOT NULL,
    email           VARCHAR(255) NOT NULL,
    idnumber        VARCHAR(100),              -- External CMS ID for cross-reference
    moodle_login_url TEXT,                     -- Direct Moodle login URL if generated
    created_by      UUID REFERENCES cms_users(id) ON DELETE SET NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

COMMENT ON TABLE participants IS 'Moodle users created and managed through this CMS panel.';
COMMENT ON COLUMN participants.moodle_user_id IS 'The user ID returned by Moodle core_user_create_users.';
COMMENT ON COLUMN participants.idnumber IS 'Optional external identifier (e.g. employee ID).';

-- ============================================================
-- TABLE: enrollments
-- Course enrollment records per participant
-- ============================================================
CREATE TABLE IF NOT EXISTS enrollments (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    participant_id  UUID NOT NULL REFERENCES participants(id) ON DELETE CASCADE,
    moodle_user_id  INTEGER NOT NULL,
    course_id       INTEGER NOT NULL,
    course_name     VARCHAR(255) NOT NULL,
    category_id     INTEGER NOT NULL,
    category_name   VARCHAR(255) NOT NULL,
    role_id         INTEGER NOT NULL DEFAULT 5,   -- 5 = Student, 3 = Teacher, 4 = Non-editing teacher
    start_date      DATE NOT NULL,
    end_date        DATE,                          -- NULL = no expiry
    timestart       BIGINT NOT NULL DEFAULT 0,     -- Unix timestamp (UTC)
    timeend         BIGINT NOT NULL DEFAULT 0,     -- Unix timestamp (UTC), 0 = no expiry
    status          enrollment_status NOT NULL DEFAULT 'pending',
    suspend         BOOLEAN NOT NULL DEFAULT FALSE,
    enrolled_by     UUID REFERENCES cms_users(id) ON DELETE SET NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

COMMENT ON TABLE enrollments IS 'Per-participant per-course Moodle enrollment records.';
COMMENT ON COLUMN enrollments.role_id IS '5=Student, 3=Teacher, 4=Non-editing teacher';
COMMENT ON COLUMN enrollments.timeend IS '0 means no expiry';
COMMENT ON COLUMN enrollments.suspend IS 'When true the enrollment is suspended in Moodle';

-- ============================================================
-- TABLE: audit_logs
-- Every action taken by any CMS user
-- ============================================================
CREATE TABLE IF NOT EXISTS audit_logs (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    actor_id        UUID REFERENCES cms_users(id) ON DELETE SET NULL,
    action          VARCHAR(100) NOT NULL,  -- e.g. 'create_admin', 'enroll', 'unenroll'
    target_type     VARCHAR(100),           -- e.g. 'cms_user', 'participant', 'enrollment'
    target_id       TEXT,                   -- UUID or Moodle int ID as string
    payload         JSONB,                  -- Request payload
    moodle_response JSONB,                  -- Raw Moodle API response
    ip_address      INET,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

COMMENT ON TABLE audit_logs IS 'Immutable audit trail of every action performed in the CMS panel.';
COMMENT ON COLUMN audit_logs.action IS 'Allowed values: login, create_admin, deactivate_admin, reset_password, create_participant, enroll, update_enrollment, unenroll, update_moodle_config';

-- ============================================================
-- INDEXES
-- ============================================================

-- cms_users
CREATE INDEX IF NOT EXISTS idx_cms_users_role         ON cms_users (role);
CREATE INDEX IF NOT EXISTS idx_cms_users_is_active    ON cms_users (is_active);
CREATE INDEX IF NOT EXISTS idx_cms_users_email        ON cms_users (email);

-- participants
CREATE INDEX IF NOT EXISTS idx_participants_moodle_user_id ON participants (moodle_user_id);
CREATE INDEX IF NOT EXISTS idx_participants_email          ON participants (email);
CREATE INDEX IF NOT EXISTS idx_participants_created_by     ON participants (created_by);

-- enrollments
CREATE INDEX IF NOT EXISTS idx_enrollments_participant_id  ON enrollments (participant_id);
CREATE INDEX IF NOT EXISTS idx_enrollments_moodle_user_id  ON enrollments (moodle_user_id);
CREATE INDEX IF NOT EXISTS idx_enrollments_course_id       ON enrollments (course_id);
CREATE INDEX IF NOT EXISTS idx_enrollments_category_id     ON enrollments (category_id);
CREATE INDEX IF NOT EXISTS idx_enrollments_status          ON enrollments (status);
CREATE INDEX IF NOT EXISTS idx_enrollments_timeend         ON enrollments (timeend);

-- audit_logs
CREATE INDEX IF NOT EXISTS idx_audit_logs_actor_id    ON audit_logs (actor_id);
CREATE INDEX IF NOT EXISTS idx_audit_logs_action      ON audit_logs (action);
CREATE INDEX IF NOT EXISTS idx_audit_logs_target_type ON audit_logs (target_type, target_id);
CREATE INDEX IF NOT EXISTS idx_audit_logs_created_at  ON audit_logs (created_at DESC);

-- ============================================================
-- UPDATED_AT TRIGGER
-- ============================================================

CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE TRIGGER trg_cms_users_updated_at
    BEFORE UPDATE ON cms_users
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE OR REPLACE TRIGGER trg_enrollments_updated_at
    BEFORE UPDATE ON enrollments
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
