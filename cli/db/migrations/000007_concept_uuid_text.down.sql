-- Reverses 000007: text -> uuid. Only safe if every row still holds a valid
-- RFC 4122 UUID (true immediately after 000007, false once any CIEL/legacy
-- token concept has been seeded) — best-effort revert, matches convention.
ALTER TABLE "public"."concepts"
  ALTER COLUMN "uuid" TYPE uuid USING "uuid"::uuid,
  ALTER COLUMN "uuid" SET DEFAULT gen_random_uuid();
