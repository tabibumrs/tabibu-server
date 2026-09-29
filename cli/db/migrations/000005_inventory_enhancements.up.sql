ALTER TABLE "public"."inventory_dispenses" ADD COLUMN "processed_at" timestamptz;

ALTER TABLE "public"."inventory_items" ADD COLUMN "category" text NOT NULL DEFAULT 'supply';
ALTER TABLE "public"."inventory_items" ADD CONSTRAINT "inventory_items_ck_category"
    CHECK ("category" IN ('drug', 'supply', 'equipment'));
