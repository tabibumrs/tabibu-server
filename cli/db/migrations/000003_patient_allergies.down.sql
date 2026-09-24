ALTER TABLE "public"."patients" ADD COLUMN "allergy_status" text NOT NULL DEFAULT 'unknown';

DROP TABLE IF EXISTS "public"."patient_allergies";
DROP TYPE IF EXISTS "public"."allergy_category_enum";
