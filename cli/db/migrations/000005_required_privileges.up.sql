-- Convert required_privilege (nullable text) to required_privileges (jsonb array).
-- Existing single-privilege values are wrapped in an array; NULLs become [].
ALTER TABLE extensions
  ADD COLUMN required_privileges jsonb NOT NULL DEFAULT '[]';

UPDATE extensions
  SET required_privileges = CASE
    WHEN required_privilege IS NULL THEN '[]'::jsonb
    ELSE jsonb_build_array(required_privilege)
  END;

ALTER TABLE extensions
  DROP COLUMN required_privilege;
