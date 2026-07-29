-- persons.email had no uniqueness guarantee at all — two persons could share
-- the same email with nothing to stop it. Adding a plain UNIQUE constraint,
-- matching the style already used everywhere else in this schema (no partial/
-- expression indexes exist here). NULL emails remain unaffected: Postgres
-- treats NULL as distinct under UNIQUE.
ALTER TABLE persons ADD CONSTRAINT persons_email_key UNIQUE (email);
