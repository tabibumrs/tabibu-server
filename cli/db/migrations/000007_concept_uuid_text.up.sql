-- concepts.uuid holds a mix of OCL/CIEL legacy mnemonic tokens (e.g.
-- "887AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA") and genuine RFC 4122 UUIDs from
-- the upstream OpenConceptLab bundle. Postgres's native uuid type rejects the
-- legacy tokens on INSERT. OpenMRS itself models this column as an opaque
-- CHAR(38), never RFC-4122-validated — match that by using text here.
-- USING uuid::text is a lossless cast; existing rows are all valid
-- gen_random_uuid() output, so no data is altered, only the column type.
ALTER TABLE "public"."concepts"
  ALTER COLUMN "uuid" TYPE text USING "uuid"::text,
  ALTER COLUMN "uuid" SET DEFAULT gen_random_uuid()::text;
