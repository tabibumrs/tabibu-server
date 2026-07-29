-- Speeds up type-scoped identifier search (WHERE identifier_type_id = ?),
-- added alongside modules/patients' new optional IdentifierType search
-- filter — this FK column had no index at all before.
CREATE INDEX "patient_identifiers_ix_identifier_type" ON "public"."patient_identifiers" ("identifier_type_id");
