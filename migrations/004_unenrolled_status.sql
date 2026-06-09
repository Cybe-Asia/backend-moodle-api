-- ============================================================
-- Migration 004: Add 'unenrolled' enrollment status
-- Changes hard DELETE to soft DELETE (status = 'unenrolled')
-- so unenrolled participants remain visible in the list.
-- ============================================================

-- PostgreSQL only allows adding enum values, not removing.
-- We add 'unenrolled' as a new status.
ALTER TYPE enrollment_status ADD VALUE IF NOT EXISTS 'unenrolled';
