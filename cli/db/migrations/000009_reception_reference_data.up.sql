-- Reception/registration reference data — journey §1b, §1d.
INSERT INTO "public"."patient_identifier_types" ("name", "description", "required") VALUES
  ('National ID',       'Kenyan national identity card number', false),
  ('Passport',          'Passport number',                       false),
  ('Birth Certificate', 'Birth certificate number (minors)',     false)
ON CONFLICT ("name") DO NOTHING;

INSERT INTO "public"."person_attribute_types" ("name", "description", "datatype") VALUES
  ('preferred_language', 'Preferred language for consultations and communication', 'text')
ON CONFLICT ("name") DO NOTHING;

-- relationship_types has no unique constraint yet; add one so the seed row
-- below is safely re-runnable (mirrors 000008's constraint-hardening idiom).
ALTER TABLE "public"."relationship_types" DROP CONSTRAINT IF EXISTS "relationship_types_a_is_to_b_key";
ALTER TABLE "public"."relationship_types" ADD CONSTRAINT "relationship_types_a_is_to_b_key" UNIQUE ("a_is_to_b");

INSERT INTO "public"."relationship_types" ("a_is_to_b", "b_is_to_a", "description") VALUES
  ('Next of Kin', 'Next of Kin', 'Generic next-of-kin relationship captured at reception (journey §1b)')
ON CONFLICT ("a_is_to_b") DO NOTHING;

INSERT INTO "public"."visit_types" ("name", "description") VALUES
  ('Outpatient', 'Standard outpatient visit')
ON CONFLICT ("name") DO NOTHING;

INSERT INTO "public"."encounter_types" ("name", "description") VALUES
  ('Triage', 'Nurse/clinical officer triage assessment: vitals, chief complaint, queue assignment')
ON CONFLICT ("name") DO NOTHING;
