ALTER TABLE "public"."inventory_items" DROP CONSTRAINT IF EXISTS "inventory_items_ck_category";
ALTER TABLE "public"."inventory_items" DROP COLUMN IF EXISTS "category";

ALTER TABLE "public"."inventory_dispenses" DROP COLUMN IF EXISTS "processed_at";
