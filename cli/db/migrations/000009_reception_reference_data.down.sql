DELETE FROM "public"."encounter_types" WHERE "name" = 'Triage';
DELETE FROM "public"."visit_types" WHERE "name" = 'Outpatient';
DELETE FROM "public"."relationship_types" WHERE "a_is_to_b" = 'Next of Kin';
ALTER TABLE "public"."relationship_types" DROP CONSTRAINT IF EXISTS "relationship_types_a_is_to_b_key";
DELETE FROM "public"."person_attribute_types" WHERE "name" = 'preferred_language';
DELETE FROM "public"."patient_identifier_types" WHERE "name" IN ('National ID', 'Passport', 'Birth Certificate');
