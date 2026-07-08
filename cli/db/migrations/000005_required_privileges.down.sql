-- Restore required_privilege (nullable text) from required_privileges (jsonb array).
-- Only the first element of the array is preserved.
ALTER TABLE extensions
  ADD COLUMN required_privilege text;

UPDATE extensions
  SET required_privilege = CASE
    WHEN jsonb_array_length(required_privileges) > 0 THEN required_privileges ->> 0
    ELSE NULL
  END;

ALTER TABLE extensions
  DROP COLUMN required_privileges;
