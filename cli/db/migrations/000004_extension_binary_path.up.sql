ALTER TABLE "public"."extensions"
    ADD COLUMN IF NOT EXISTS "binary_path" text NOT NULL DEFAULT 'bin/extension';
