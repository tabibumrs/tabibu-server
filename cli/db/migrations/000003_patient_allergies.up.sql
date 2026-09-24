CREATE TYPE "public"."allergy_category_enum" AS ENUM ('drug', 'food', 'environment', 'other');

CREATE TABLE "public"."patient_allergies" (
    "id" bigserial NOT NULL,
    "patient_id" uuid NOT NULL,
    "encounter_id" bigint,
    "category" allergy_category_enum NOT NULL DEFAULT 'other',
    "allergen_concept" int,
    "allergen_non_coded" text,
    "reaction_concept" int,
    "reaction_non_coded" text,
    "severity" severity_enum,
    "clinical_status" condition_status_enum NOT NULL DEFAULT 'active',
    "onset_date" timestamptz,
    "comment" text,
    "created_at" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "created_by" uuid,
    "voided" boolean NOT NULL DEFAULT false,
    "voided_by" uuid,
    "date_voided" timestamptz,
    "void_reason" text,
    PRIMARY KEY ("id"),
    CHECK (allergen_concept IS NOT NULL OR allergen_non_coded IS NOT NULL)
);

CREATE INDEX "patient_allergies_ix_patient_id" ON "public"."patient_allergies" ("patient_id");

ALTER TABLE "public"."patient_allergies" ADD CONSTRAINT "fk_patient_allergies_patient_id_patients_id" FOREIGN KEY("patient_id") REFERENCES "public"."patients"("id");
ALTER TABLE "public"."patient_allergies" ADD CONSTRAINT "fk_patient_allergies_encounter_id_encounters_id" FOREIGN KEY("encounter_id") REFERENCES "public"."encounters"("id");
ALTER TABLE "public"."patient_allergies" ADD CONSTRAINT "fk_patient_allergies_allergen_concept_concepts_id" FOREIGN KEY("allergen_concept") REFERENCES "public"."concepts"("id");
ALTER TABLE "public"."patient_allergies" ADD CONSTRAINT "fk_patient_allergies_reaction_concept_concepts_id" FOREIGN KEY("reaction_concept") REFERENCES "public"."concepts"("id");
ALTER TABLE "public"."patient_allergies" ADD CONSTRAINT "fk_patient_allergies_created_by_users_id" FOREIGN KEY("created_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."patient_allergies" ADD CONSTRAINT "fk_patient_allergies_voided_by_users_id" FOREIGN KEY("voided_by") REFERENCES "public"."users"("id");

ALTER TABLE "public"."patients" DROP COLUMN "allergy_status";
