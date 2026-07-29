-- visit_types becomes the source of truth for a visit's care_setting —
-- CreateVisit previously hardcoded every visit's care_setting to
-- 'outpatient' regardless of the chosen visit type. Each catalog entry now
-- declares its own care setting; CreateVisit copies it onto the visit row.
ALTER TABLE visit_types ADD COLUMN care_setting care_setting_enum NOT NULL DEFAULT 'outpatient';

-- Fix up any already-bootstrapped "Inpatient" row, which would otherwise
-- inherit the 'outpatient' default above. Idempotent — safe to re-run.
UPDATE visit_types SET care_setting = 'inpatient' WHERE name = 'Inpatient';
