ALTER TABLE "public"."patient_conditions" RENAME COLUMN "category" TO "category_non_coded";
ALTER TABLE "public"."patient_conditions" ADD COLUMN "category_concept" int;

ALTER TABLE "public"."patient_conditions" ADD CONSTRAINT "fk_patient_conditions_category_concept_concepts_id" FOREIGN KEY("category_concept") REFERENCES "public"."concepts"("id");
