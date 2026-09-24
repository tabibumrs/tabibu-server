ALTER TABLE "public"."patient_conditions" DROP CONSTRAINT IF EXISTS "fk_patient_conditions_category_concept_concepts_id";
ALTER TABLE "public"."patient_conditions" DROP COLUMN IF EXISTS "category_concept";
ALTER TABLE "public"."patient_conditions" RENAME COLUMN "category_non_coded" TO "category";
