-- Retire/soft-delete support for roles, matching the same audit-column shape
-- already used by users (retired/retired_by/date_retired/retire_reason) —
-- needed so RetireRole can follow the same pattern as RetireUser/VoidPatient
-- rather than a hard DELETE on a table other rows (users, role_privileges)
-- FK into.
ALTER TABLE roles
  ADD COLUMN retired boolean NOT NULL DEFAULT false,
  ADD COLUMN retired_by uuid,
  ADD COLUMN date_retired timestamptz,
  ADD COLUMN retire_reason text;
