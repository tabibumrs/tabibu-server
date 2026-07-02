-- Rollback migration 000001: drop and recreate the public schema.
-- WARNING: This destroys ALL data. Only for development/test environments.
DROP SCHEMA public CASCADE;
CREATE SCHEMA public;
GRANT ALL ON SCHEMA public TO postgres;
GRANT ALL ON SCHEMA public TO public;
