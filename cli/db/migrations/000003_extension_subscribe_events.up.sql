ALTER TABLE "public"."extensions"
    ADD COLUMN IF NOT EXISTS "subscribe_events" jsonb NOT NULL DEFAULT '[]';
