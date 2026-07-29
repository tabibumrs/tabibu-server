ALTER TABLE roles
  DROP COLUMN retired,
  DROP COLUMN retired_by,
  DROP COLUMN date_retired,
  DROP COLUMN retire_reason;
