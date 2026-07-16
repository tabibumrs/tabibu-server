-- Adds the unique keys the concept-gateway seed pipeline needs as ON
-- CONFLICT targets so periodic re-seeding upserts instead of duplicating.
-- concepts (uuid), concept_classes/concept_datatypes/concept_reference_sources
-- (name), and concept_reference_terms (concept_source_id, code) already have
-- a usable unique key and are untouched here.
--
-- Each ADD CONSTRAINT is preceded by a DROP CONSTRAINT IF EXISTS on the same
-- name so this migration is safe to re-run after recovering from a dirty
-- state (`db migrate force <prev-version>` + `db migrate up`) without
-- erroring on a constraint left behind by an earlier partial attempt.
ALTER TABLE "public"."concept_names"
  DROP CONSTRAINT IF EXISTS "concept_names_concept_id_name_locale_key";
ALTER TABLE "public"."concept_names"
  ADD CONSTRAINT "concept_names_concept_id_name_locale_key" UNIQUE ("concept_id", "name", "locale");

ALTER TABLE "public"."concept_descriptions"
  DROP CONSTRAINT IF EXISTS "concept_descriptions_concept_id_locale_key";
ALTER TABLE "public"."concept_descriptions"
  ADD CONSTRAINT "concept_descriptions_concept_id_locale_key" UNIQUE ("concept_id", "locale");

ALTER TABLE "public"."concept_answers"
  DROP CONSTRAINT IF EXISTS "concept_answers_concept_id_answer_concept_key";
ALTER TABLE "public"."concept_answers"
  ADD CONSTRAINT "concept_answers_concept_id_answer_concept_key" UNIQUE ("concept_id", "answer_concept");

ALTER TABLE "public"."concept_sets"
  DROP CONSTRAINT IF EXISTS "concept_sets_set_concept_member_concept_key";
ALTER TABLE "public"."concept_sets"
  ADD CONSTRAINT "concept_sets_set_concept_member_concept_key" UNIQUE ("set_concept", "member_concept");

-- concept_reference_maps already has UNIQUE(concept_id, concept_reference_term_id, map_type)
-- from 000001 — including map_type in the key means a re-fetch that changes a
-- mapping's map_type would insert a second row instead of updating the
-- existing one. Add a stricter 2-column constraint as the seed pipeline's
-- ON CONFLICT target; the old 3-column one is left in place (redundant, but
-- its auto-generated name isn't safely derivable from this dump to DROP
-- blindly, and Postgres allows multiple overlapping UNIQUE constraints with
-- no conflict between them).
ALTER TABLE "public"."concept_reference_maps"
  DROP CONSTRAINT IF EXISTS "concept_reference_maps_concept_id_concept_reference_term_id_key";
ALTER TABLE "public"."concept_reference_maps"
  ADD CONSTRAINT "concept_reference_maps_concept_id_concept_reference_term_id_key" UNIQUE ("concept_id", "concept_reference_term_id");
