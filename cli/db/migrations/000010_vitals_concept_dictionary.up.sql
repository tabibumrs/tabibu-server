-- Vital Signs concept dictionary — journey §2a.
--
-- 9 of these 11 concepts are real, globally-recognized CIEL concepts (the
-- same UUIDs shipped in every stock OpenMRS/CIEL install) confirmed present
-- in a real Concept Gateway bundle sample (concept_response.json), imported
-- here verbatim (uuid, class, datatype, concept_numerics ranges) rather than
-- invented — so a future real gateway seed of these same concepts converges
-- cleanly via the existing ON CONFLICT (uuid) DO UPDATE upsert instead of
-- creating duplicates. Only BMI and MUAC have no CIEL match in the sample and
-- are freshly-authored v4 UUIDs, per concepts_and_concept_dictionary.md §11
-- ("not imported -> generate v4").
--
-- concept_classes/concept_datatypes: create only what's missing — safe on a
-- DB that already has these from a real gateway seed.
INSERT INTO "public"."concept_classes" ("name", "description") VALUES
  ('Finding', 'An observed clinical finding, e.g. a vital sign measurement'),
  ('Test',    'A laboratory or point-of-care test result'),
  ('ConvSet', 'A convenience grouping of frequently-used concepts, e.g. Vital Signs')
ON CONFLICT ("name") DO NOTHING;

INSERT INTO "public"."concept_datatypes" ("name") VALUES ('Numeric'), ('N/A')
ON CONFLICT ("name") DO NOTHING;

-- The "Vital Signs" ConvSet itself (real CIEL uuid 1114AAA...): is_set=true,
-- datatype=N/A — a set concept groups vocabulary, it is never itself
-- assigned a value (concepts_and_concept_dictionary.md §9).
INSERT INTO "public"."concepts" ("uuid", "concept_class_id", "datatype_id", "is_set")
VALUES ('1114AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA',
  (SELECT id FROM concept_classes WHERE name = 'ConvSet'),
  (SELECT id FROM concept_datatypes WHERE name = 'N/A'), true)
ON CONFLICT ("uuid") DO NOTHING;

-- The 11 member vitals: 9 real CIEL concepts (class=Finding except Blood
-- glucose=Test, matching the sample exactly) + 2 locally-authored (BMI, MUAC).
INSERT INTO "public"."concepts" ("uuid", "concept_class_id", "datatype_id", "is_set") VALUES
  ('5089AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA', (SELECT id FROM concept_classes WHERE name='Finding'), (SELECT id FROM concept_datatypes WHERE name='Numeric'), false), -- Weight
  ('5090AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA', (SELECT id FROM concept_classes WHERE name='Finding'), (SELECT id FROM concept_datatypes WHERE name='Numeric'), false), -- Height
  ('41f228e8-f3a1-4c8d-b9d3-148eec0cb279', (SELECT id FROM concept_classes WHERE name='Finding'), (SELECT id FROM concept_datatypes WHERE name='Numeric'), false), -- BMI (local)
  ('5088AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA', (SELECT id FROM concept_classes WHERE name='Finding'), (SELECT id FROM concept_datatypes WHERE name='Numeric'), false), -- Temperature
  ('5085AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA', (SELECT id FROM concept_classes WHERE name='Finding'), (SELECT id FROM concept_datatypes WHERE name='Numeric'), false), -- Systolic BP
  ('5086AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA', (SELECT id FROM concept_classes WHERE name='Finding'), (SELECT id FROM concept_datatypes WHERE name='Numeric'), false), -- Diastolic BP
  ('5087AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA', (SELECT id FROM concept_classes WHERE name='Finding'), (SELECT id FROM concept_datatypes WHERE name='Numeric'), false), -- Pulse
  ('5242AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA', (SELECT id FROM concept_classes WHERE name='Finding'), (SELECT id FROM concept_datatypes WHERE name='Numeric'), false), -- Respiratory rate
  ('5092AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA', (SELECT id FROM concept_classes WHERE name='Finding'), (SELECT id FROM concept_datatypes WHERE name='Numeric'), false), -- SpO2
  ('887AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA', (SELECT id FROM concept_classes WHERE name='Test'),    (SELECT id FROM concept_datatypes WHERE name='Numeric'), false), -- Blood glucose
  ('cbbefbd5-395b-47e8-940c-2a960ee7da06', (SELECT id FROM concept_classes WHERE name='Finding'), (SELECT id FROM concept_datatypes WHERE name='Numeric'), false)  -- MUAC (local)
ON CONFLICT ("uuid") DO NOTHING;

INSERT INTO "public"."concept_names" ("concept_id", "name", "locale", "locale_preferred", "name_type")
SELECT c.id, v.name, 'en', true, 'FULLY_SPECIFIED'
FROM (VALUES
  ('1114AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA', 'Vital signs'),
  ('5089AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA', 'Weight (kg)'),
  ('5090AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA', 'Height (cm)'),
  ('41f228e8-f3a1-4c8d-b9d3-148eec0cb279', 'Body Mass Index (BMI)'),
  ('5088AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA', 'Temperature (C)'),
  ('5085AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA', 'Systolic blood pressure'),
  ('5086AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA', 'Diastolic blood pressure'),
  ('5087AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA', 'Pulse'),
  ('5242AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA', 'Respiratory rate'),
  ('5092AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA', 'SpO2'),
  ('887AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA', 'Blood glucose'),
  ('cbbefbd5-395b-47e8-940c-2a960ee7da06', 'Mid-Upper Arm Circumference (MUAC)')
) AS v(uuid, name)
JOIN "public"."concepts" c ON c.uuid = v.uuid
ON CONFLICT ("concept_id", "name", "locale") DO NOTHING;

-- Clinical ranges — units + normal/critical/absolute bounds. The 9 real CIEL
-- concepts' values are taken verbatim from the sample gateway bundle. BMI and
-- MUAC use standard adult/paediatric clinical reference ranges.
INSERT INTO "public"."concept_numerics"
  ("id", "low_absolute", "low_critical", "low_normal", "hi_normal", "hi_critical", "hi_absolute", "units", "allow_decimal", "display_precision")
SELECT c.id, v.low_absolute, v.low_critical, v.low_normal, v.hi_normal, v.hi_critical, v.hi_absolute, v.units, v.allow_decimal, v.display_precision
FROM (VALUES
  ('5089AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA', 0.0::numeric,  NULL::numeric, NULL::numeric, NULL::numeric, NULL::numeric, 250.0::numeric, 'kg',          true,  NULL::int),
  ('5090AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA', 10.0,          NULL,          NULL,          NULL,           NULL,          272.0,          'cm',          true,  NULL),
  ('41f228e8-f3a1-4c8d-b9d3-148eec0cb279', 10.0,          16.0,          18.5,          24.9,           40.0,          80.0,           'kg/m2',       true,  1),
  ('5088AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA', 25.0,          NULL,          35.0,          37.7,           39.0,          47.0,           'C',           true,  NULL),
  ('5085AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA', 0.0,           90.0,          100.0,         140.0,          180.0,         300.0,          'mmHg',        false, NULL),
  ('5086AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA', 0.0,           50.0,          60.0,          90.0,           110.0,         200.0,          'mmHg',        false, NULL),
  ('5087AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA', 0.0,           45.0,          60.0,          100.0,          110.0,         300.0,          'beats/min',   false, NULL),
  ('5242AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA', 0.0,           10.0,          12.0,          18.0,           24.0,          99.0,           NULL,          false, NULL),
  ('5092AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA', 0.0,           90.0,          95.0,          NULL,           NULL,          100.0,          '%',           false, NULL),
  ('887AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA', 0.0,           NULL,          NULL,          NULL,           NULL,          NULL,           'mg/dl',       false, NULL),
  ('cbbefbd5-395b-47e8-940c-2a960ee7da06', 5.0,           11.5,          12.5,          NULL,           NULL,          50.0,           'cm',          true,  1)
) AS v(uuid, low_absolute, low_critical, low_normal, hi_normal, hi_critical, hi_absolute, units, allow_decimal, display_precision)
JOIN "public"."concepts" c ON c.uuid = v.uuid
ON CONFLICT ("id") DO NOTHING;

-- Set membership, sort_weight in the journey doc's own field order.
INSERT INTO "public"."concept_sets" ("set_concept", "member_concept", "sort_weight")
SELECT s.id, m.id, v.sort_weight
FROM (VALUES
  ('5089AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA', 1),  -- Weight
  ('5090AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA', 2),  -- Height
  ('41f228e8-f3a1-4c8d-b9d3-148eec0cb279', 3),  -- BMI
  ('5088AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA', 4),  -- Temperature
  ('5085AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA', 5),  -- Systolic BP
  ('5086AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA', 6),  -- Diastolic BP
  ('5087AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA', 7),  -- Pulse
  ('5242AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA', 8),  -- Respiratory rate
  ('5092AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA', 9),  -- SpO2
  ('887AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA', 10), -- Blood glucose
  ('cbbefbd5-395b-47e8-940c-2a960ee7da06', 11)  -- MUAC
) AS v(uuid, sort_weight)
JOIN "public"."concepts" m ON m.uuid = v.uuid
CROSS JOIN (SELECT id FROM "public"."concepts" WHERE uuid = '1114AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA') s
ON CONFLICT ("set_concept", "member_concept") DO NOTHING;
