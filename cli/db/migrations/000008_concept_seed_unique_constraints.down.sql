ALTER TABLE "public"."concept_reference_maps"
  DROP CONSTRAINT IF EXISTS "concept_reference_maps_concept_id_concept_reference_term_id_key";

ALTER TABLE "public"."concept_sets"
  DROP CONSTRAINT IF EXISTS "concept_sets_set_concept_member_concept_key";

ALTER TABLE "public"."concept_answers"
  DROP CONSTRAINT IF EXISTS "concept_answers_concept_id_answer_concept_key";

ALTER TABLE "public"."concept_descriptions"
  DROP CONSTRAINT IF EXISTS "concept_descriptions_concept_id_locale_key";

ALTER TABLE "public"."concept_names"
  DROP CONSTRAINT IF EXISTS "concept_names_concept_id_name_locale_key";
