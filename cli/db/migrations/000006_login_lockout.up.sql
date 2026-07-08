-- Account lockout tracking for the login rate-limiting/lockout policy
-- (Phase 3 auth hardening). Per-user state, so columns go directly on users
-- rather than a separate log table.
ALTER TABLE users
  ADD COLUMN failed_login_attempts int NOT NULL DEFAULT 0,
  ADD COLUMN locked_until timestamptz;
