-- =============================================================================
-- Tabibu MRS — schema v6.5 (PostgreSQL)
-- Concept- and department-driven generic design
-- v6.1: concept UUID/descriptions/map_type validation; FHIR/HIE tables
-- v6.2: vitals → obs (concept-driven); drop organizations, consents,
--       provenance_records, vital_sign_definitions; remove SAME-AS-SELF
-- v6.3: notifications.deleted/notification_targets.deleted_at -> voided,
--       matching the voided-bool soft-delete convention everywhere else
-- v6.4: drugs/orderables (+ their attribute tables) moved into "10.
--       Inventory and dispensing" — inventory now owns the full orderable
--       catalog, not just stock; orderables.inventory_item_id optionally
--       links a service to the equipment/item it depends on (e.g. an MRI
--       scan to the MRI machine); orders.station_id optionally narrows an
--       order to one of its department's stations (mirrors
--       encounters.station_id)
-- v6.5: installations.country/currency_code added — the frontend's prices
--       now render in the installation's own currency instead of a
--       hardcoded USD default
-- v6.6: files — one polymorphic file store (avatars, image galleries,
--       patient documents, attachments, logo) shared by every module; see
--       "Files" below
-- =============================================================================
-- Design thesis
--   Everything orderable, every result, and every report is generic and driven
--   by the concept dictionary + a department_id, with department/class-scoped
--   ATTRIBUTE TYPES carrying the fields that differ between services. Adding a
--   new department or service is DATA, not DDL.
--
--   GENERIC SPINES
--     * orderable          — the catalog (concept + department + price)
--     * orders             — one order table for lab/imaging/drug/procedure/...
--     * obs                — one typed value store for every result/observation
--                            (vitals are obs rows grouped via obs_group_id)
--     * clinical_document  — one store for every report/note/summary
--     * *_attribute_type / *_attribute — per-department/class custom fields
--
--   TYPED EXCEPTIONS (kept first-class on one principle: type what is dangerous,
--   must be unique, or integrates with an external system)
--     * drug + drug_order  — medication safety & regulation (dose/route/schedule)
--     * specimen           — lab sample unique number + collection lifecycle
--     * imaging_study       — unique DICOM study UID + PACS linkage
--
--   Conventions: uuid is used only where it is the primary identity or an
--   externally useful identifier; the redundant per-table uuid columns from v5
--   are intentionally not carried forward. bigint/bigserial is used for
--   high-volume rows; money is numeric(12,2); timestamptz is used throughout.
--   Clinical tables carry created/updated/voided fields, and lookups carry
--   retired fields. Attribute values are text; the attribute_type declares the
--   datatype and (for coded) the concept domain.
-- =============================================================================
CREATE SCHEMA IF NOT EXISTS "public";
CREATE EXTENSION IF NOT EXISTS pgcrypto;


-- =============================================================================
-- 1. System-constant enums
-- Clinical vocabulary remains in concepts; enums are limited to stable system
-- states used by constraints and application control flow.
-- =============================================================================
CREATE TYPE "public"."allergy_category_enum" AS ENUM ('drug', 'food', 'environment', 'other');
CREATE TYPE "public"."appointment_status_enum" AS ENUM ('scheduled', 'rescheduled', 'ongoing', 'completed', 'cancelled');
CREATE TYPE "public"."attr_datatype_enum" AS ENUM ('text', 'numeric', 'boolean', 'date', 'datetime', 'coded');
CREATE TYPE "public"."blood_group_enum" AS ENUM ('A+', 'A-', 'B+', 'B-', 'AB+', 'AB-', 'O+', 'O-');
CREATE TYPE "public"."care_setting_enum" AS ENUM ('outpatient', 'inpatient');
CREATE TYPE "public"."certainty_enum" AS ENUM ('confirmed', 'provisional', 'differential');
CREATE TYPE "public"."condition_status_enum" AS ENUM ('active', 'inactive', 'resolved');
CREATE TYPE "public"."encounter_status_enum" AS ENUM ('open', 'ongoing', 'closed', 'cancelled');
CREATE TYPE "public"."laterality_enum" AS ENUM ('left', 'right', 'bilateral', 'midline', 'not_applicable');
CREATE TYPE "public"."obs_interpretation_enum" AS ENUM ('normal', 'low', 'high', 'critical', 'abnormal');
CREATE TYPE "public"."obs_status_enum" AS ENUM ('preliminary', 'final', 'amended', 'cancelled');
CREATE TYPE "public"."order_status_enum" AS ENUM ('ordered', 'pending_payment', 'in_progress', 'completed', 'cancelled');
CREATE TYPE "public"."payment_status_enum" AS ENUM ('unpaid', 'partial', 'paid', 'waived');
CREATE TYPE "public"."payment_type_enum" AS ENUM ('cash', 'mpesa', 'private_insurance', 'sha');
CREATE TYPE "public"."severity_enum" AS ENUM ('mild', 'moderate', 'severe', 'critical');
CREATE TYPE "public"."sex_enum" AS ENUM ('male', 'female', 'other', 'unknown');
CREATE TYPE "public"."triage_priority_enum" AS ENUM ('emergency', 'urgent', 'not_urgent');
CREATE TYPE "public"."visit_status_enum" AS ENUM ('active', 'closed', 'cancelled');
CREATE TYPE "public"."form_status_enum" AS ENUM ('draft', 'submitted');
CREATE TYPE "public"."bill_status_enum" AS ENUM ('open', 'partial', 'paid', 'waived', 'cancelled');
CREATE TYPE "public"."concept_map_type_enum" AS ENUM (
    'SAME-AS',
    'NARROWER-THAN',
    'BROADER-THAN'
);

-- =============================================================================
-- 2. Person, patient, identity, and demographics
-- V6 keeps person/patient ids as UUID primary identities, removes the duplicate
-- uuid columns used in V5, and folds the common person_name fields into persons.
-- Repeating or optional demographics stay in address, relationship, identifier,
-- and attribute side tables.
-- =============================================================================
CREATE TABLE "public"."persons" (
    "id" uuid NOT NULL,
    "sex" sex_enum NOT NULL DEFAULT 'unknown',
    "birthdate" date,
    "birthdate_estimated" boolean NOT NULL DEFAULT false,
    "dead" boolean NOT NULL DEFAULT false,
    "death_date" timestamptz,
    "cause_of_death" int,
    "primary_phone" text,
    "alt_phone" text,
    "email" text UNIQUE,
    "photo_url" text,
    "created_at" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "created_by" uuid,
    "updated_at" timestamptz,
    "updated_by" uuid,
    "voided" boolean NOT NULL DEFAULT false,
    "voided_by" uuid,
    "date_voided" timestamptz,
    "void_reason" text,
    "salutation" text,
    "given_name" text,
    "middle_name" text,
    "family_name" text,
    PRIMARY KEY ("id")
);

CREATE TABLE "public"."person_addresses" (
    "id" bigserial NOT NULL,
    "person_id" uuid NOT NULL,
    "preferred" boolean NOT NULL DEFAULT true,
    "address_line_1" text,
    "address_line_2" text,
    "village" text,
    "sub_location" text,
    "location" text,
    "ward" text,
    "sub_county" text,
    "county" text,
    "city" text,
    "postal_code" text,
    "country" text NOT NULL DEFAULT 'Kenya',
    "latitude" numeric(9, 6),
    "longitude" numeric(9, 6),
    "voided" boolean NOT NULL DEFAULT false,
    PRIMARY KEY ("id")
);

CREATE TABLE "public"."person_attributes" (
    "id" bigserial NOT NULL,
    "person_id" uuid NOT NULL,
    "attribute_type_id" int NOT NULL,
    "value_reference" text NOT NULL,
    "voided" boolean NOT NULL DEFAULT false,
    PRIMARY KEY ("id")
);

CREATE TABLE "public"."person_attribute_types" (
    "id" serial NOT NULL,
    "name" text NOT NULL UNIQUE,
    "description" text,
    "datatype" attr_datatype_enum NOT NULL DEFAULT 'text',
    "concept_domain" int,
    "sort_weight" int NOT NULL DEFAULT 0,
    "retired" boolean NOT NULL DEFAULT false,
    PRIMARY KEY ("id")
);

CREATE TABLE "public"."relationships" (
    "id" bigserial NOT NULL,
    "person_a" uuid NOT NULL,
    "person_b" uuid NOT NULL,
    "relationship_type_id" int NOT NULL,
    "is_emergency_contact" boolean NOT NULL DEFAULT false,
    "is_next_of_kin" boolean NOT NULL DEFAULT false,
    "voided" boolean NOT NULL DEFAULT false,
    PRIMARY KEY ("id"),
    CHECK (person_a <> person_b)
);

CREATE TABLE "public"."relationship_types" (
    "id" serial NOT NULL,
    "a_is_to_b" text NOT NULL,
    "b_is_to_a" text NOT NULL,
    "description" text,
    "retired" boolean NOT NULL DEFAULT false,
    PRIMARY KEY ("id"),
    UNIQUE ("a_is_to_b")
);

CREATE TABLE "public"."patients" (
    "id" uuid NOT NULL,
    "blood_group" blood_group_enum,
    "created_at" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "created_by" uuid,
    "voided" boolean NOT NULL DEFAULT false,
    "voided_by" uuid,
    "date_voided" timestamptz,
    "void_reason" text,
    PRIMARY KEY ("id")
);

CREATE TABLE "public"."patient_identifier_types" (
    "id" serial NOT NULL,
    "name" text NOT NULL UNIQUE,
    "description" text,
    "system_uri" text,
    "format_regex" text,
    "required" boolean NOT NULL DEFAULT false,
    "retired" boolean NOT NULL DEFAULT false,
    PRIMARY KEY ("id")
);

CREATE TABLE "public"."patient_identifiers" (
    "id" bigserial NOT NULL,
    "patient_id" uuid NOT NULL,
    "identifier_type_id" int NOT NULL,
    "identifier" text NOT NULL,
    "issuing_country" text,
    "expiry" date,
    "preferred" boolean NOT NULL DEFAULT false,
    "voided" boolean NOT NULL DEFAULT false,
    PRIMARY KEY ("id")
);

CREATE INDEX "patient_identifiers_ix_identifier_type" ON "public"."patient_identifiers" ("identifier_type_id");

CREATE TABLE "public"."patient_conditions" (
    "id" bigserial NOT NULL,
    "patient_id" uuid NOT NULL,
    "condition_concept" int,
    "condition_non_coded" text,
    "category_concept" int,
    "category_non_coded" text,
    "clinical_status" condition_status_enum NOT NULL DEFAULT 'active',
    "laterality" laterality_enum NOT NULL DEFAULT 'not_applicable',
    "severity" severity_enum,
    "onset_date" timestamptz,
    "end_date" timestamptz,
    "additional_detail" text,
    "encounter_id" bigint,
    "created_at" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "created_by" uuid,
    "voided" boolean NOT NULL DEFAULT false,
    PRIMARY KEY ("id"),
    CHECK (condition_concept IS NOT NULL OR condition_non_coded IS NOT NULL)
);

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

-- =============================================================================
-- 3. Access control and staff identity
-- V5 had a separate provider table. V6 treats staff/provider users as users with
-- department and specialty links, while person_id keeps the human identity.
-- =============================================================================
CREATE TABLE "public"."users" (
    "id" uuid NOT NULL DEFAULT gen_random_uuid() UNIQUE,
    "person_id" uuid NOT NULL,
    "username" text NOT NULL UNIQUE,
    "password_hash" text NOT NULL,
    "role_id" int NOT NULL,
    "is_active" boolean NOT NULL DEFAULT true,
    "created_at" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "created_by" uuid,
    "retired" boolean NOT NULL DEFAULT false,
    "retired_by" uuid,
    "date_retired" timestamptz,
    "retire_reason" text,
    "department_id" bigint NOT NULL,
    "specialty" int,
    "failed_login_attempts" int NOT NULL DEFAULT 0,
    "locked_until" timestamptz,
    PRIMARY KEY ("id")
);

CREATE TABLE "public"."user_settings" (
    "user_id" uuid NOT NULL,
    "settings" jsonb NOT NULL DEFAULT '{}'::jsonb,
    "created_at" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" timestamptz,
    PRIMARY KEY ("user_id"),
    CHECK (jsonb_typeof(settings) = 'object')
);

CREATE TABLE "public"."roles" (
    "id" serial NOT NULL,
    "name" text NOT NULL UNIQUE,
    "role_group" text NOT NULL,
    "description" text,
    "retired" boolean NOT NULL DEFAULT false,
    "retired_by" uuid,
    "date_retired" timestamptz,
    "retire_reason" text,
    PRIMARY KEY ("id")
);

CREATE TABLE "public"."role_privileges" (
    "role_id" integer NOT NULL,
    "privilege" text NOT NULL,
    PRIMARY KEY ("role_id", "privilege")
);

-- =============================================================================
-- 4. Facilities, departments, stations, and queues
-- Departments are the internal scoping mechanism for orderables, attributes,
-- staff, inventory, and routing. Facility identity lives in installations
-- (single row populated at first setup; extra jsonb absorbs future fields).
-- =============================================================================
CREATE TABLE "public"."installations" (
    "id" serial NOT NULL,
    "schema_version" text NOT NULL,
    "app_version" text NOT NULL,
    "facility_name" text,
    "kmhfl_code" text,
    "county" text,
    "sub_county" text,
    -- country is free text (not ISO 3166 validated), same latitude as
    -- county/sub_county. currency_code is an ISO 4217 code (e.g. "KES",
    -- "USD") the frontend's Price component passes straight into
    -- Intl.NumberFormat — no separate symbol/decimal-places column needed.
    "country" text,
    "currency_code" text,
    "installed_at" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "installed_by" text NOT NULL,
    "extra" jsonb NOT NULL DEFAULT '{}'::jsonb,
    PRIMARY KEY ("id"),
    CHECK (jsonb_typeof(extra) = 'object')
);

CREATE TABLE "public"."stations" (
    "id" bigserial NOT NULL,
    "department_id" bigint NOT NULL,
    "name" text NOT NULL,
    "station_number" text NOT NULL,
    "is_active" boolean NOT NULL DEFAULT true,
    PRIMARY KEY ("id")
);

CREATE TABLE "public"."departments" (
    "id" bigserial NOT NULL,
    "name" text NOT NULL,
    "code" text NOT NULL UNIQUE,
    "department_group" text NOT NULL,
    "classification" text,
    "parent_department_id" bigint,
    "department_head_id" uuid,
    "contact_phone" text,
    "contact_email" text,
    "description" text,
    "display_order" int NOT NULL DEFAULT 0,
    "is_active" boolean NOT NULL DEFAULT true,
    "created_at" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "created_by" uuid,
    "retired" boolean NOT NULL DEFAULT false,
    PRIMARY KEY ("id")
);

CREATE TABLE "public"."devices" (
    "id" bigserial NOT NULL,
    "device_identifier" text NOT NULL UNIQUE,
    "device_name" text NOT NULL,
    "platform" text NOT NULL,
    "last_ip_address" text,
    "station_id" bigint NOT NULL,
    "department_id" bigint NOT NULL,
    PRIMARY KEY ("id")
);

CREATE TABLE "public"."patient_queues" (
    "id" bigserial NOT NULL,
    "visit_id" bigint NOT NULL,
    "department_id" bigint,
    "patient_id" uuid NOT NULL,
    "service" text NOT NULL,
    "priority" triage_priority_enum NOT NULL DEFAULT 'not_urgent',
    "rank" numeric(18, 2),
    "ticket_number" text,
    "expires_at" timestamptz,
    "created_at" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY ("id")
);
-- Indexes
CREATE INDEX "patient_queues_ix_queue_active" ON "public"."patient_queues" ("department_id", "priority", "rank");

-- =============================================================================
-- 5. Concept dictionary
-- Concepts provide the clinical vocabulary for orderables, observations,
-- diagnoses, document types, coded answers, numeric ranges, and external maps.
-- Each concept carries a stable uuid for OCL/CIEL import and FHIR CodeSystem
-- identity; descriptions and reference maps support display and exchange.
-- uuid is text, not the native uuid type: OCL/CIEL sources mix genuine RFC
-- 4122 UUIDs with legacy mnemonic-style tokens (e.g. "887AAA...AAA") that a
-- validated uuid column would reject on import — OpenMRS itself stores this
-- as an opaque CHAR(38) for the same reason.
-- =============================================================================
CREATE TABLE "public"."concepts" (
    "id" serial NOT NULL,
    "uuid" text NOT NULL DEFAULT gen_random_uuid()::text,
    "concept_class_id" int NOT NULL,
    "datatype_id" int NOT NULL,
    "is_set" boolean NOT NULL DEFAULT false,
    "version" text,
    "created_at" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "created_by" uuid,
    "updated_at" timestamptz,
    "updated_by" uuid,
    "retired" boolean NOT NULL DEFAULT false,
    "retired_by" uuid,
    "retire_reason" text,
    PRIMARY KEY ("id"),
    UNIQUE ("uuid")
);
-- Index
CREATE INDEX "concepts_ix_concepts_uuid" ON "public"."concepts" ("uuid");

CREATE TABLE "public"."concept_classes" (
    "id" serial NOT NULL,
    "name" text NOT NULL UNIQUE,
    "description" text,
    "retired" boolean NOT NULL DEFAULT false,
    PRIMARY KEY ("id")
);

CREATE TABLE "public"."concept_datatypes" (
    "id" serial NOT NULL,
    "name" text NOT NULL UNIQUE,
    PRIMARY KEY ("id")
);

CREATE TABLE "public"."concept_names" (
    "id" serial NOT NULL,
    "concept_id" int NOT NULL,
    "name" text NOT NULL,
    "locale" text NOT NULL DEFAULT 'en',
    "locale_preferred" boolean NOT NULL DEFAULT false,
    "name_type" text,
    "voided" boolean NOT NULL DEFAULT false,
    PRIMARY KEY ("id"),
    UNIQUE ("concept_id", "name", "locale")
);

CREATE TABLE "public"."concept_descriptions" (
    "id" serial NOT NULL,
    "concept_id" int NOT NULL,
    "description" text NOT NULL,
    "locale" text NOT NULL DEFAULT 'en',
    "voided" boolean NOT NULL DEFAULT false,
    PRIMARY KEY ("id"),
    UNIQUE ("concept_id", "locale")
);

CREATE TABLE "public"."concept_answers" (
    "id" serial NOT NULL,
    "concept_id" int NOT NULL,
    "answer_concept" int NOT NULL,
    "sort_weight" int NOT NULL DEFAULT 0,
    PRIMARY KEY ("id"),
    UNIQUE ("concept_id", "answer_concept")
);

CREATE TABLE "public"."concept_sets" (
    "id" serial NOT NULL,
    "set_concept" int NOT NULL,
    "member_concept" int NOT NULL,
    "sort_weight" int NOT NULL DEFAULT 0,
    PRIMARY KEY ("id"),
    UNIQUE ("set_concept", "member_concept")
);

CREATE TABLE "public"."concept_numerics" (
    "id" int NOT NULL,
    "hi_absolute" numeric,
    "hi_critical" numeric,
    "hi_normal" numeric,
    "low_normal" numeric,
    "low_critical" numeric,
    "low_absolute" numeric,
    "units" text,
    "allow_decimal" boolean NOT NULL DEFAULT true,
    "display_precision" int,
    PRIMARY KEY ("id")
);

CREATE TABLE "public"."concept_reference_sources" (
    "id" serial NOT NULL,
    "name" text NOT NULL UNIQUE,
    "description" text,
    "fhir_system_uri" text,
    "retired" boolean NOT NULL DEFAULT false,
    PRIMARY KEY ("id")
);

CREATE TABLE "public"."concept_reference_terms" (
    "id" serial NOT NULL,
    "concept_source_id" int NOT NULL,
    "code" text NOT NULL,
    "name" text,
    "retired" boolean NOT NULL DEFAULT false,
    PRIMARY KEY ("id"),
    UNIQUE ("concept_source_id", "code")
);

CREATE TABLE "public"."concept_reference_maps" (
    "id" serial NOT NULL,
    "concept_id" int NOT NULL,
    "concept_reference_term_id" int NOT NULL,
    -- SAME-AS: cross-terminology equivalence (e.g. Malaria -> ICD-10 B54).
    -- NARROWER-THAN / BROADER-THAN: reporting roll-ups at query time.
    "map_type" concept_map_type_enum NOT NULL DEFAULT 'SAME-AS',
    PRIMARY KEY ("id"),
    UNIQUE ("concept_id", "concept_reference_term_id")
);

-- =============================================================================
-- 6. Inpatient administration
-- Admissions, wards, beds, and visitors model inpatient location and stay
-- details while still linking back to visits, patients, and encounter diagnoses.
-- =============================================================================
CREATE TABLE "public"."admissions" (
    "id" bigserial NOT NULL,
    "patient_id" uuid NOT NULL,
    "visit_id" bigint,
    "ward_id" bigint NOT NULL,
    "bed_id" bigint,
    "diagnosis_id" bigint,
    "admission_date" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "discharge_date" timestamptz,
    "discharged" boolean NOT NULL DEFAULT false,
    "admitted_by" uuid,
    "payment_type" payment_type_enum NOT NULL,
    "created_at" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "created_by" uuid,
    "voided" boolean NOT NULL DEFAULT false,
    PRIMARY KEY ("id")
);

CREATE TABLE "public"."wards" (
    "id" bigserial NOT NULL,
    "name" text NOT NULL,
    "department_id" bigint NOT NULL,
    "bed_count" int NOT NULL DEFAULT 0,
    "retired" boolean NOT NULL DEFAULT false,
    PRIMARY KEY ("id")
);

CREATE TABLE "public"."beds" (
    "id" bigserial NOT NULL,
    "ward_id" bigint NOT NULL,
    "bed_number" text NOT NULL,
    "bed_type" text,
    "is_occupied" boolean NOT NULL DEFAULT false,
    PRIMARY KEY ("id")
);

CREATE TABLE "public"."visitors" (
    "id" uuid NOT NULL DEFAULT gen_random_uuid() UNIQUE,
    "admission_id" bigint NOT NULL,
    "name" text NOT NULL,
    "relationship_type_id" int,
    "phone_number" text,
    "email" text,
    "identifier_type_id" int,
    "identifier_number" text,
    "created_at" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY ("id")
);

-- =============================================================================
-- 7. Orders and medication safety
-- orders is the generic request spine. drug_orders is the typed medication
-- extension for dose, route, quantity, and refill details that should not be
-- stored as unvalidated free text — it links to drugs, which now lives in
-- section 10 alongside the rest of the inventory-owned catalog.
-- =============================================================================
CREATE TABLE "public"."orders" (
    "id" bigserial NOT NULL,
    "orderable_id" bigint,
    "concept_id" int NOT NULL,
    "department_id" bigint NOT NULL,
    "patient_id" uuid NOT NULL,
    "encounter_id" bigint NOT NULL,
    "order_group_id" bigint,
    "orderer_staff_id" uuid NOT NULL,
    "order_number" text UNIQUE,
    "care_setting" care_setting_enum NOT NULL DEFAULT 'outpatient',
    "priority" triage_priority_enum NOT NULL DEFAULT 'not_urgent',
    "status" order_status_enum NOT NULL DEFAULT 'ordered',
    "payment_status" payment_status_enum NOT NULL DEFAULT 'unpaid',
    "unit_price" numeric(12, 2),
    "instructions" text,
    "order_reason_concept_id" int,
    "fulfilling_encounter_id" bigint,
    "fulfilled_by" uuid,
    "date_activated" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "scheduled_date" timestamptz,
    "date_fulfilled" timestamptz,
    "date_stopped" timestamptz,
    "previous_order_id" bigint,
    -- Optionally narrows department_id to one of its stations — unvalidated
    -- passthrough, same convention as encounters.station_id. No station-
    -- based routing logic reads this yet (see v6.4 changelog note above).
    "station_id" bigint,
    "created_at" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "created_by" uuid,
    "voided" boolean NOT NULL DEFAULT false,
    "voided_by" uuid,
    "date_voided" timestamptz,
    "void_reason" text,
    PRIMARY KEY ("id")
);
-- Indexes
CREATE INDEX "orders_ix_orders_concept" ON "public"."orders" ("concept_id");
CREATE INDEX "orders_ix_orders_dept_status" ON "public"."orders" ("department_id", "status");
CREATE INDEX "orders_ix_orders_encounter" ON "public"."orders" ("encounter_id");
CREATE INDEX "orders_ix_orders_patient" ON "public"."orders" ("patient_id", "date_activated");

CREATE TABLE "public"."order_attribute_types" (
    "id" serial NOT NULL,
    "name" text NOT NULL,
    "description" text,
    "department_id" bigint,
    "concept_class_id" int,
    "datatype" attr_datatype_enum NOT NULL DEFAULT 'text',
    "concept_id" int,
    "required" boolean NOT NULL DEFAULT false,
    "sort_weight" int NOT NULL DEFAULT 0,
    "retired" boolean NOT NULL DEFAULT false,
    PRIMARY KEY ("id")
);

CREATE TABLE "public"."order_groups" (
    "id" bigserial NOT NULL,
    "patient_id" uuid NOT NULL,
    "encounter_id" bigint,
    "set_name" text,
    "created_at" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "created_by" uuid,
    "voided" boolean NOT NULL DEFAULT false,
    PRIMARY KEY ("id")
);

CREATE TABLE "public"."order_attributes" (
    "id" bigserial NOT NULL,
    "order_id" bigint NOT NULL,
    "attribute_type_id" int NOT NULL,
    "value_reference" text NOT NULL,
    "voided" boolean NOT NULL DEFAULT false,
    PRIMARY KEY ("id")
);
-- Indexes
CREATE INDEX "order_attributes_ix_order_attribute_order" ON "public"."order_attributes" ("order_id");

CREATE TABLE "public"."drug_orders" (
    "id" bigint NOT NULL,
    "drug_id" uuid,
    "drug_non_coded" text,
    "dose" numeric,
    "dose_unit_concept_id" int,
    "dose_route_concept_id" int,
    "frequency" text,
    "duration" int,
    "duration_units" int,
    "quantity" numeric,
    "quantity_units" int,
    "num_refills" int,
    "as_needed" boolean NOT NULL DEFAULT false,
    "dosing_instructions" text,
    PRIMARY KEY ("id"),
    CHECK (dose IS NULL OR dose > 0),
    CHECK (quantity IS NULL OR quantity >= 0)
);

CREATE TABLE "public"."inventory_dispenses" (
    "id" uuid NOT NULL DEFAULT gen_random_uuid() UNIQUE,
    "inventory_item_id" uuid NOT NULL,
    "batch_id" uuid,
    "department_id" bigint NOT NULL,
    "patient_id" uuid NOT NULL,
    "order_id" bigint,
    "drug_order_id" bigint,
    "quantity" numeric NOT NULL,
    "dispensed_by" uuid,
    "dispensed_at" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "notes" text,
    "processed_at" timestamptz,
    PRIMARY KEY ("id")
);

-- =============================================================================
-- 8. Visit/encounter workflow
-- Visits and encounters provide the clinical workflow spine around orders.
-- The orderable service catalog itself (+ its attribute tables) now lives in
-- section 10, alongside the rest of the inventory-owned catalog.
-- =============================================================================
CREATE TABLE "public"."visits" (
    "id" bigserial NOT NULL,
    "patient_id" uuid NOT NULL,
    "visit_type_id" int NOT NULL,
    "care_setting" care_setting_enum NOT NULL DEFAULT 'outpatient',
    "status" visit_status_enum NOT NULL DEFAULT 'active',
    "department_id" bigint,
    "payment_type" payment_type_enum,
    "date_started" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "date_stopped" timestamptz,
    "created_at" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "created_by" uuid,
    "voided" boolean NOT NULL DEFAULT false,
    "voided_by" uuid,
    "date_voided" timestamptz,
    "void_reason" text,
    PRIMARY KEY ("id")
);

CREATE TABLE "public"."visit_types" (
    "id" serial NOT NULL,
    "name" text NOT NULL UNIQUE,
    "description" text,
    "care_setting" care_setting_enum NOT NULL DEFAULT 'outpatient',
    "retired" boolean NOT NULL DEFAULT false,
    PRIMARY KEY ("id")
);

CREATE TABLE "public"."encounters" (
    "id" bigserial NOT NULL,
    "visit_id" bigint NOT NULL,
    "patient_id" uuid NOT NULL,
    "encounter_type_id" int NOT NULL,
    "department_id" bigint,
    "station_id" bigint,
    "status" encounter_status_enum NOT NULL DEFAULT 'open',
    "encounter_datetime" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "ended_at" timestamptz,
    "chief_complaint" text,
    "summary" text,
    "created_at" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "created_by" uuid,
    "voided" boolean NOT NULL DEFAULT false,
    "voided_by" uuid,
    "date_voided" timestamptz,
    "void_reason" text,
    PRIMARY KEY ("id")
);
-- Indexes
CREATE INDEX "encounters_ix_encounter_patient" ON "public"."encounters" ("patient_id", "encounter_datetime");
CREATE INDEX "encounters_ix_encounter_visit" ON "public"."encounters" ("visit_id");

CREATE TABLE "public"."encounter_types" (
    "id" serial NOT NULL,
    "name" text NOT NULL UNIQUE,
    "description" text,
    "retired" boolean NOT NULL DEFAULT false,
    PRIMARY KEY ("id")
);

CREATE TABLE "public"."encounter_roles" (
    "id" serial NOT NULL,
    "name" text NOT NULL UNIQUE,
    "retired" boolean NOT NULL DEFAULT false,
    PRIMARY KEY ("id")
);

CREATE TABLE "public"."encounter_provider" (
    "id" bigserial NOT NULL,
    "encounter_id" bigint NOT NULL,
    "staff_id" uuid NOT NULL,
    "encounter_role_id" int NOT NULL,
    "voided" boolean NOT NULL DEFAULT false,
    PRIMARY KEY ("id")
);

CREATE TABLE "public"."encounter_diagnosis" (
    "id" bigserial NOT NULL,
    "encounter_id" bigint NOT NULL,
    "patient_id" uuid NOT NULL,
    "condition_id" bigint,
    "diagnosis_concept" int,
    "diagnosis_non_coded" text,
    "certainty" certainty_enum NOT NULL DEFAULT 'provisional',
    "rank" text NOT NULL DEFAULT 'primary',
    "severity" severity_enum,
    "diagnosed_by" uuid,
    "diagnosed_at" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "created_at" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "created_by" uuid,
    "voided" boolean NOT NULL DEFAULT false,
    PRIMARY KEY ("id"),
    CHECK (diagnosis_concept IS NOT NULL OR diagnosis_non_coded IS NOT NULL)
);
-- Indexes
CREATE INDEX "encounter_diagnosis_ix_diagnosis_encounter" ON "public"."encounter_diagnosis" ("encounter_id");

CREATE TABLE "public"."appointments" (
    "id" bigserial NOT NULL,
    "patient_id" uuid NOT NULL,
    "department_id" bigint NOT NULL,
    "staff_id" uuid,
    "scheduled_at" timestamptz NOT NULL,
    "duration_mins" int NOT NULL DEFAULT 30,
    "status" appointment_status_enum NOT NULL DEFAULT 'scheduled',
    "booking_origin" text,
    "created_at" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "created_by" uuid,
    "voided" boolean NOT NULL DEFAULT false,
    PRIMARY KEY ("id")
);
-- Indexes
CREATE INDEX "appointments_ix_appointment_patient" ON "public"."appointments" ("patient_id", "scheduled_at");

CREATE TABLE "public"."care_episode" (
    "id" bigserial NOT NULL,
    "patient_id" uuid NOT NULL,
    "condition_concept" int,
    "episode_number" text,
    "status" text NOT NULL DEFAULT 'planned',
    "treatment_goal" text,
    "care_plan" text,
    "lead_staff_id" uuid,
    "department_id" bigint,
    "started_at" timestamptz,
    "target_completion" timestamptz,
    "completed_at" timestamptz,
    "outcome_summary" text,
    "created_at" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "created_by" uuid,
    "voided" boolean NOT NULL DEFAULT false,
    "condition_id" bigint,
    PRIMARY KEY ("id")
);

-- =============================================================================
-- 9. Results, specimens, and clinical documents
-- obs stores all typed clinical results including vital signs (grouped via
-- obs_group_id). Specimens are first-class because they carry lab sample
-- identifiers and collection/rejection lifecycle details.
-- =============================================================================
CREATE TABLE "public"."obs" (
    "id" bigserial NOT NULL,
    "patient_id" uuid NOT NULL,
    "encounter_id" bigint,
    "order_id" bigint,
    "specimen_id" bigint,
    "care_episode_id" bigint,
    "concept_id" int NOT NULL,
    "obs_datetime" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "obs_group_id" bigint,
    "value_numeric" numeric,
    "value_coded" int,
    "value_text" text,
    "value_datetime" timestamptz,
    "value_boolean" boolean,
    "value_complex" text,
    "value_units" text,
    "reference_range" text,
    "body_site" laterality_enum,
    "status" obs_status_enum NOT NULL DEFAULT 'final',
    "interpretation" obs_interpretation_enum,
    "is_critical" boolean NOT NULL DEFAULT false,
    "comments" text,
    "reported_by" uuid,
    "reported_at" timestamptz,
    "verified_by" uuid,
    "verified_at" timestamptz,
    "created_at" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "created_by" uuid,
    "voided" boolean NOT NULL DEFAULT false,
    "voided_by" uuid,
    "date_voided" timestamptz,
    "void_reason" text,
    "previous_version" bigint,
    "form_submission_id" bigint,
    "form_field_id"      int,
    "signer_person_id"   uuid,
    PRIMARY KEY ("id")
);
-- Indexes
CREATE INDEX "obs_ix_obs_critical" ON "public"."obs" ("is_critical");
CREATE INDEX "obs_ix_obs_encounter" ON "public"."obs" ("encounter_id");
CREATE INDEX "obs_ix_obs_group" ON "public"."obs" ("obs_group_id");
CREATE INDEX "obs_ix_obs_order" ON "public"."obs" ("order_id");
CREATE INDEX "obs_ix_obs_patient_concept" ON "public"."obs" ("patient_id", "concept_id", "obs_datetime");

CREATE TABLE "public"."specimens" (
    "id" bigserial NOT NULL,
    "order_id" bigint NOT NULL,
    "specimen_number" text NOT NULL UNIQUE,
    "specimen_type" text NOT NULL,
    "collected_at" timestamptz,
    "collected_by" uuid,
    "is_rejected" boolean NOT NULL DEFAULT false,
    "rejection_reason" text,
    "created_at" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "voided" boolean NOT NULL DEFAULT false,
    PRIMARY KEY ("id")
);

CREATE TABLE "public"."clinical_documents" (
    "id" bigserial NOT NULL,
    "concept_type" int NOT NULL,
    "patient_id" uuid NOT NULL,
    "encounter_id" bigint,
    "order_id" bigint,
    "department_id" bigint,
    "author_id" uuid NOT NULL,
    "title" text,
    "body" text NOT NULL,
    "recommendation" text,
    "status" obs_status_enum NOT NULL DEFAULT 'final',
    "created_at" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "created_by" uuid,
    "updated_at" timestamptz,
    "updated_by" uuid,
    "voided" boolean NOT NULL DEFAULT false,
    "voided_by" uuid,
    "date_voided" timestamptz,
    "void_reason" text,
    PRIMARY KEY ("id")
);
-- Indexes
CREATE INDEX "clinical_documents_ix_document_encounter" ON "public"."clinical_documents" ("encounter_id");
CREATE INDEX "clinical_documents_ix_document_order" ON "public"."clinical_documents" ("order_id");

CREATE TABLE "public"."clinical_document_templates" (
    "id" serial NOT NULL,
    "template_name" text NOT NULL UNIQUE,
    "concept_type" int NOT NULL,
    "body_template" text NOT NULL,
    "retired" boolean NOT NULL DEFAULT false,
    PRIMARY KEY ("id")
);

-- =============================================================================
-- 10. Inventory and dispensing
-- Inventory remains department-scoped and can link either to a generic concept
-- or a drug. Batch and movement tables preserve stock traceability, while item
-- attributes handle department-specific inventory metadata. Inventory also
-- owns the full orderable catalog (drugs, orderables + their attribute
-- tables) — what exists, pricing, codes — not just stock: orders references
-- these by id and checks stock informationally before creating an order, but
-- never owns or gates their creation.
-- =============================================================================
CREATE TABLE "public"."drugs" (
    "id" uuid NOT NULL DEFAULT gen_random_uuid() UNIQUE,
    "concept_id" int NOT NULL,
    "generic_name" text NOT NULL,
    "strength" text,
    "dosage_form" text,
    "therapeutic_class" text,
    "schedule_class" text,
    "is_controlled" boolean NOT NULL DEFAULT false,
    "is_active" boolean NOT NULL DEFAULT true,
    PRIMARY KEY ("id")
);

CREATE TABLE "public"."inventory_items" (
    "id" uuid NOT NULL DEFAULT gen_random_uuid() UNIQUE,
    "department_id" bigint NOT NULL,
    "concept_id" int,
    "drug_id" uuid,
    "item_name" text NOT NULL,
    "item_code" text NOT NULL UNIQUE,
    "unit_of_measure" text,
    "current_quantity" numeric NOT NULL DEFAULT 0,
    "reorder_level" numeric,
    "category" text NOT NULL DEFAULT 'supply',
    "is_active" boolean NOT NULL DEFAULT true,
    "created_at" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "created_by" uuid,
    "updated_at" timestamptz,
    "updated_by" uuid,
    "retired" boolean NOT NULL DEFAULT false,
    PRIMARY KEY ("id"),
    CONSTRAINT "inventory_items_ck_category" CHECK ("category" IN ('drug', 'supply', 'equipment'))
);
-- Indexes
CREATE INDEX "inventory_items_ix_inventory_item_dept" ON "public"."inventory_items" ("department_id", "is_active");

CREATE TABLE "public"."orderables" (
    "id" bigserial NOT NULL,
    "concept_id" int NOT NULL,
    "department_id" bigint NOT NULL,
    "code" text NOT NULL UNIQUE,
    "price" numeric(12, 2) NOT NULL DEFAULT 0,
    "quantity" numeric(12, 2) NOT NULL DEFAULT 0,
    "is_panel" boolean NOT NULL DEFAULT false,
    "is_active" boolean NOT NULL DEFAULT true,
    "created_at" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "created_by" uuid,
    "updated_at" timestamptz,
    "updated_by" uuid,
    "retired" boolean NOT NULL DEFAULT false,
    -- Optionally links this orderable to the inventory item it depends on
    -- (e.g. an "MRI scan" orderable to the "MRI machine" equipment item) —
    -- any item category, catalog link only, no reservation/availability
    -- tracking (see v6.4 changelog note above).
    "inventory_item_id" uuid,
    PRIMARY KEY ("id")
);
-- Indexes
CREATE INDEX "orderables_ix_orderable_concept" ON "public"."orderables" ("concept_id");
CREATE INDEX "orderables_ix_orderable_dept" ON "public"."orderables" ("department_id", "is_active");

CREATE TABLE "public"."orderable_attribute_types" (
    "id" serial NOT NULL,
    "name" text NOT NULL,
    "description" text,
    "department_id" bigint,
    "concept_class_id" int,
    "datatype" attr_datatype_enum NOT NULL DEFAULT 'text',
    "concept_id" int,
    "required" boolean NOT NULL DEFAULT false,
    "sort_weight" int NOT NULL DEFAULT 0,
    "retired" boolean NOT NULL DEFAULT false,
    PRIMARY KEY ("id")
);

CREATE TABLE "public"."orderable_attributes" (
    "id" bigserial NOT NULL,
    "orderable_id" bigint NOT NULL,
    "attribute_type_id" int NOT NULL,
    "value_reference" text NOT NULL,
    PRIMARY KEY ("id")
);

CREATE TABLE "public"."inventory_item_attribute_types" (
    "id" serial NOT NULL,
    "name" text NOT NULL,
    "description" text,
    "department_id" bigint,
    "concept_class_id" int,
    "datatype" attr_datatype_enum NOT NULL DEFAULT 'text',
    "concept_id" int,
    "required" boolean NOT NULL DEFAULT false,
    "sort_weight" int NOT NULL DEFAULT 0,
    "retired" boolean NOT NULL DEFAULT false,
    PRIMARY KEY ("id")
);

CREATE TABLE "public"."inventory_item_attributes" (
    "id" bigserial NOT NULL,
    "inventory_item_id" uuid NOT NULL,
    "attribute_type_id" int NOT NULL,
    "value_reference" text NOT NULL,
    PRIMARY KEY ("id")
);

CREATE TABLE "public"."inventory_batches" (
    "id" uuid NOT NULL DEFAULT gen_random_uuid() UNIQUE,
    "inventory_item_id" uuid NOT NULL,
    "batch_number" text NOT NULL,
    "expiry_date" date,
    "quantity" numeric NOT NULL DEFAULT 0,
    "created_at" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY ("id")
);

CREATE TABLE "public"."inventory_movements" (
    "id" uuid NOT NULL DEFAULT gen_random_uuid() UNIQUE,
    "inventory_item_id" uuid NOT NULL,
    "batch_id" uuid,
    "department_id" bigint,
    "movement_type" text NOT NULL,
    "quantity" numeric NOT NULL,
    "performed_by" uuid,
    "notes" text,
    "created_at" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY ("id")
);
-- Indexes
CREATE INDEX "inventory_movements_ix_inventory_movement_item" ON "public"."inventory_movements" ("inventory_item_id");

-- =============================================================================
-- 11. Imaging integration
-- Imaging studies stay typed because DICOM study UIDs, accession numbers, PACS
-- links, and series/instance counts are external-system integration points.
-- =============================================================================
CREATE TABLE "public"."imaging_studies" (
    "id" bigserial NOT NULL,
    "order_id" bigint NOT NULL,
    "study_instance_uid" text NOT NULL UNIQUE,
    "accession_number" text UNIQUE,
    "study_description" text,
    "series_count" int,
    "instance_count" int,
    "performed_at" timestamptz,
    "pacs_viewer_url" text,
    "created_at" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY ("id")
);

-- =============================================================================
-- 12. Specialty clinical workflows
-- These tables cover procedure, session, and patient-device workflows where
-- structured operational data is useful, while still linking to concepts,
-- encounters, and care episodes.
-- =============================================================================
CREATE TABLE "public"."clinical_procedures" (
    "id" bigserial NOT NULL,
    "patient_id" uuid NOT NULL,
    "department_id" bigint NOT NULL,
    "care_episode_id" bigint,
    "encounter_id" bigint,
    "procedure_concept" int,
    "procedure_name" text NOT NULL,
    "stage_number" smallint NOT NULL DEFAULT 1,
    "stages_planned" smallint,
    "laterality" laterality_enum NOT NULL DEFAULT 'not_applicable',
    "status" text NOT NULL DEFAULT 'planned',
    "scheduled_for" timestamptz,
    "performed_at" timestamptz,
    "surgeon_id" uuid,
    "assistant_id" uuid,
    "anaesthetist_id" uuid,
    "anaesthesia_type" text,
    "theatre" text,
    "duration_mins" int,
    "implants_used" text,
    "operative_notes" text,
    "complications" text,
    "created_at" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "created_by" uuid,
    "voided" boolean NOT NULL DEFAULT false,
    PRIMARY KEY ("id")
);

CREATE TABLE "public"."clinical_sessions" (
    "id" bigserial NOT NULL,
    "patient_id" uuid NOT NULL,
    "department_id" bigint NOT NULL,
    "care_episode_id" bigint,
    "encounter_id" bigint,
    "discipline" text NOT NULL,
    "therapist_id" uuid NOT NULL,
    "session_date" timestamptz NOT NULL,
    "duration_mins" int,
    "session_goals" text,
    "activities" text,
    "modalities" text,
    "caregiver_education" text,
    "pain_pre" smallint,
    "pain_post" smallint,
    "progress_notes" text,
    "next_session" timestamptz,
    "created_at" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "created_by" uuid,
    "voided" boolean NOT NULL DEFAULT false,
    PRIMARY KEY ("id"),
    CHECK (pain_pre IS NULL OR pain_pre BETWEEN 0 AND 10),
    CHECK (pain_post IS NULL OR pain_post BETWEEN 0 AND 10)
);

CREATE TABLE "public"."patient_devices" (
    "id" bigserial NOT NULL,
    "patient_id" uuid NOT NULL,
    "department_id" bigint NOT NULL,
    "care_episode_id" bigint,
    "encounter_id" bigint,
    "device_concept" int,
    "device_category" text,
    "laterality" laterality_enum NOT NULL DEFAULT 'not_applicable',
    "measurements" text,
    "materials" text,
    "fabricated_by" uuid,
    "measured_at" timestamptz,
    "fitted_at" timestamptz,
    "dispensed_at" timestamptz,
    "cost" numeric(12, 2),
    "payer_covered" boolean NOT NULL DEFAULT false,
    "review_due" timestamptz,
    "replacement_due" timestamptz,
    "status" text NOT NULL DEFAULT 'measured',
    "notes" text,
    "created_at" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "created_by" uuid,
    "voided" boolean NOT NULL DEFAULT false,
    PRIMARY KEY ("id")
);

-- =============================================================================
-- 13. Audit log
-- Populated asynchronously by the application (buffered, periodic flush).
-- The server enqueues audit events on write; a background worker drains them
-- here. Keeps audit off the synchronous hot path. old_values / new_values hold
-- the full row snapshot as jsonb so no join is needed to reconstruct history.
-- =============================================================================
CREATE TABLE "public"."audit_logs" (
    "id"            bigserial NOT NULL,
    "table_name"    text NOT NULL,
    "row_id"        text NOT NULL,
    "action"        text NOT NULL,
    "performed_by"  uuid,
    "performed_at"  timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "ip_address"    text,
    "old_values"    jsonb,
    "new_values"    jsonb,
    "success"       boolean NOT NULL DEFAULT true,
    "notes"         text,
    PRIMARY KEY ("id")
);
-- Indexes
CREATE INDEX "audit_logs_ix_table_row" ON "public"."audit_logs" ("table_name", "row_id");
CREATE INDEX "audit_logs_ix_performed_at" ON "public"."audit_logs" ("performed_at");
CREATE INDEX "audit_logs_ix_performed_by" ON "public"."audit_logs" ("performed_by");

-- =============================================================================
-- 14. Forms
-- form_definitions is the reusable template. form_fields defines each field:
--   obs         → concept-backed, writes an obs row on submission
--   display     → read-only pre-fill from another table/column (source validated
--                 at write time by the Go FormDisplayable registry; not a DB list)
--   static      → section headers / instructions; no data written
--   acknowledgment → boolean sign-off; obs.value_boolean = true on submission,
--                 obs.signer_person_id records who signed
-- A form can have multiple acknowledgment fields (one per required signer).
-- obs rows created on submission carry form_submission_id + form_field_id for
-- traceability; signer_person_id on obs identifies the signing person for
-- acknowledgment-type obs rows.
-- signer_role is an application-level enum (Go type); DB stores plain text.
-- =============================================================================
CREATE TABLE "public"."form_definitions" (
    "id"                serial NOT NULL,
    "name"              text NOT NULL,
    "version"           text NOT NULL DEFAULT '1.0',
    "concept_type"      int,
    "department_id"     bigint,
    "encounter_type_id" int,
    "description"       text,
    "published"         boolean NOT NULL DEFAULT false,
    "created_at"        timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "created_by"        uuid,
    "updated_at"        timestamptz,
    "updated_by"        uuid,
    "retired"           boolean NOT NULL DEFAULT false,
    PRIMARY KEY ("id")
);

CREATE TABLE "public"."form_fields" (
    "id"              serial NOT NULL,
    "form_id"         int NOT NULL,
    "parent_field_id" int,
    "field_type"      text NOT NULL DEFAULT 'obs',
    "concept_id"      int,
    "source_table"    text,
    "source_column"   text,
    "signer_role"     text,
    "signer_label"    text,
    "label_override"  text,
    "required"        boolean NOT NULL DEFAULT false,
    "sort_weight"     int NOT NULL DEFAULT 0,
    "section"         text,
    "default_value"   text,
    "retired"         boolean NOT NULL DEFAULT false,
    PRIMARY KEY ("id"),
    CHECK (
        (field_type = 'obs'             AND concept_id IS NOT NULL) OR
        (field_type = 'display'         AND source_table IS NOT NULL AND source_column IS NOT NULL) OR
        (field_type = 'acknowledgment') OR
        (field_type = 'static')
    )
);

CREATE TABLE "public"."form_submissions" (
    "id"                 bigserial NOT NULL,
    "form_id"            int NOT NULL,
    "patient_id"         uuid NOT NULL,
    "encounter_id"       bigint,
    "status"             form_status_enum NOT NULL DEFAULT 'draft',
    "submitted_by"       uuid,
    "submitted_at"       timestamptz,
    "physically_signed"  boolean NOT NULL DEFAULT false,
    "physical_signed_by" text,
    "physical_signed_at" timestamptz,
    "created_at"         timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "created_by"         uuid,
    "voided"             boolean NOT NULL DEFAULT false,
    "voided_by"          uuid,
    "date_voided"        timestamptz,
    "void_reason"        text,
    PRIMARY KEY ("id")
);
-- Indexes
CREATE INDEX "form_submissions_ix_patient" ON "public"."form_submissions" ("patient_id", "form_id");
CREATE INDEX "form_submissions_ix_encounter" ON "public"."form_submissions" ("encounter_id");

-- =============================================================================
-- 15. Financial records
-- payment_providers is the registry of all payment providers (cash, M-Pesa,
-- SHA, private insurers, card, combo). bills are per-visit clinical invoices
-- derived from orders. transactions are the payment orchestration layer;
-- payment_events provide an immutable event log (source of truth for state);
-- payments record settled amounts. The target_resource_id /
-- target_resource_type pattern is polymorphic — transactions can reference
-- bills, purchase orders, payroll runs, etc. without schema changes.
-- No status column on transactions — state is derived from payment_events.
-- Insurance-specific fields (claim_reference, member_number, preauth_reference)
-- are surfaced as typed columns for reconciliation queries; everything else
-- provider-specific lives in payload jsonb.
-- =============================================================================
CREATE TABLE "public"."payment_providers" (
    "provider_name" text NOT NULL,
    "provider_type" text NOT NULL,
    "display_name"  text NOT NULL,
    "is_active"     boolean NOT NULL DEFAULT true,
    "config"        jsonb NOT NULL DEFAULT '{}'::jsonb,
    PRIMARY KEY ("provider_name"),
    CHECK (jsonb_typeof(config) = 'object')
);

CREATE TABLE "public"."bills" (
    "id"            bigserial NOT NULL,
    "bill_number"   text NOT NULL UNIQUE,
    "patient_id"    uuid NOT NULL,
    "visit_id"      bigint NOT NULL,
    "status"        bill_status_enum NOT NULL DEFAULT 'open',
    "total_amount"  numeric(12,2) NOT NULL DEFAULT 0,
    "paid_amount"   numeric(12,2) NOT NULL DEFAULT 0,
    "waived_amount" numeric(12,2) NOT NULL DEFAULT 0,
    "notes"         text,
    "created_at"    timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "created_by"    uuid,
    "updated_at"    timestamptz,
    "updated_by"    uuid,
    "voided"        boolean NOT NULL DEFAULT false,
    "voided_by"     uuid,
    "date_voided"   timestamptz,
    "void_reason"   text,
    PRIMARY KEY ("id")
);
-- Indexes
CREATE INDEX "bills_ix_patient" ON "public"."bills" ("patient_id");
CREATE INDEX "bills_ix_visit"   ON "public"."bills" ("visit_id");
CREATE INDEX "bills_ix_status"  ON "public"."bills" ("status");

CREATE TABLE "public"."bill_items" (
    "id"          bigserial NOT NULL,
    "bill_id"     bigint NOT NULL,
    "order_id"    bigint,
    "description" text NOT NULL,
    "quantity"    numeric(8,2) NOT NULL DEFAULT 1,
    "unit_price"  numeric(12,2) NOT NULL,
    "subtotal"    numeric(12,2) NOT NULL,
    "discount"    numeric(12,2) NOT NULL DEFAULT 0,
    "total"       numeric(12,2) NOT NULL,
    "voided"      boolean NOT NULL DEFAULT false,
    PRIMARY KEY ("id")
);
-- Indexes
CREATE INDEX "bill_items_ix_bill"  ON "public"."bill_items" ("bill_id");
CREATE INDEX "bill_items_ix_order" ON "public"."bill_items" ("order_id");

CREATE TABLE "public"."transactions" (
    "id"                   uuid NOT NULL DEFAULT gen_random_uuid(),
    "provider"             text NOT NULL,
    "target_resource_id"   varchar(255) NOT NULL,
    "target_resource_type" text NOT NULL,
    "transaction_type"     text NOT NULL,
    "amount"               numeric(18,2) NOT NULL,
    "currency"             varchar(3) NOT NULL DEFAULT 'KES',
    "payload"              jsonb NOT NULL DEFAULT '{}'::jsonb,
    "claim_reference"      text,
    "member_number"        text,
    "preauth_reference"    text,
    "created_at"           timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at"           timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY ("id"),
    CHECK (jsonb_typeof(payload) = 'object')
);
-- Indexes
CREATE INDEX "transactions_ix_provider"         ON "public"."transactions" ("provider");
CREATE INDEX "transactions_ix_target_resource"  ON "public"."transactions" ("target_resource_id", "target_resource_type");
CREATE INDEX "transactions_ix_transaction_type" ON "public"."transactions" ("transaction_type");
CREATE INDEX "transactions_ix_claim_reference"  ON "public"."transactions" ("claim_reference");

CREATE TABLE "public"."payment_events" (
    "id"                 uuid NOT NULL DEFAULT gen_random_uuid(),
    "transaction_id"     uuid NOT NULL,
    "target_resource_id" varchar(255) NOT NULL,
    "event_type"         varchar(50) NOT NULL,
    "provider"           varchar(50) NOT NULL,
    "payload"            jsonb NOT NULL DEFAULT '{}'::jsonb,
    "created_at"         timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY ("id"),
    CHECK (jsonb_typeof(payload) = 'object')
);
-- Indexes
CREATE INDEX "payment_events_ix_transaction"     ON "public"."payment_events" ("transaction_id");
CREATE INDEX "payment_events_ix_target_resource" ON "public"."payment_events" ("target_resource_id");
CREATE INDEX "payment_events_ix_event_type"      ON "public"."payment_events" ("event_type");
CREATE INDEX "payment_events_ix_provider"        ON "public"."payment_events" ("provider");

CREATE TABLE "public"."payments" (
    "id"                 uuid NOT NULL DEFAULT gen_random_uuid(),
    "transaction_id"     uuid NOT NULL,
    "target_resource_id" varchar(255) NOT NULL,
    "provider"           varchar(50) NOT NULL,
    "amount"             numeric(18,2) NOT NULL,
    "currency"           varchar(3) NOT NULL DEFAULT 'KES',
    "status"             varchar(50) NOT NULL,
    "created_at"         timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at"         timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY ("id")
);
-- Indexes
CREATE INDEX "payments_ix_transaction"     ON "public"."payments" ("transaction_id");
CREATE INDEX "payments_ix_target_resource" ON "public"."payments" ("target_resource_id");
CREATE INDEX "payments_ix_provider"        ON "public"."payments" ("provider");

-- =============================================================================
-- 16. Notifications
-- notifications is the content record (one per notification event, shared
-- across all recipients). notification_targets fans out to each recipient;
-- person-anchored to cover both staff (with user accounts) and patients (who
-- may not have one). notification_deliveries records each per-channel dispatch
-- attempt — push, email, or SMS — with provider and delivery status.
-- push_notification_data holds Expo push tokens per user device session,
-- supporting multi-device login. Channel, provider, and status are
-- application-defined text — vocabulary extends without DB migration.
-- payload carries routing intent under payload.action for UI navigation.
-- voided boolean enables background cleanup of records older than 6 months
-- (renamed from "deleted"/"deleted_at" by migration 000011 to match the
-- voided-bool soft-delete convention used everywhere else — design.md §7).
-- =============================================================================
CREATE TABLE "public"."notifications" (
    "id"                   uuid NOT NULL DEFAULT gen_random_uuid(),
    "notification_type"    text NOT NULL,
    "title"                varchar(255) NOT NULL,
    "body"                 varchar(255) NOT NULL,
    "payload"              jsonb NOT NULL DEFAULT '{}'::jsonb,
    "image_url"            text,
    "target_resource_id"   varchar(255),
    "target_resource_type" text,
    "voided"               boolean NOT NULL DEFAULT false,
    "created_at"           timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY ("id"),
    CHECK (jsonb_typeof(payload) = 'object')
);
-- Indexes
CREATE INDEX "notifications_ix_type"            ON "public"."notifications" ("notification_type");
CREATE INDEX "notifications_ix_target_resource" ON "public"."notifications" ("target_resource_id", "target_resource_type");
CREATE INDEX "notifications_ix_voided"          ON "public"."notifications" ("voided");

CREATE TABLE "public"."notification_targets" (
    "id"              uuid NOT NULL DEFAULT gen_random_uuid(),
    "notification_id" uuid NOT NULL,
    "person_id"       uuid NOT NULL,
    "is_read"         boolean NOT NULL DEFAULT false,
    "read_at"         timestamptz,
    "created_at"      timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "voided"          boolean NOT NULL DEFAULT false,
    PRIMARY KEY ("id")
);
-- Indexes
CREATE INDEX "notification_targets_ix_notification" ON "public"."notification_targets" ("notification_id");
CREATE INDEX "notification_targets_ix_person"       ON "public"."notification_targets" ("person_id");
CREATE INDEX "notification_targets_ix_is_read"      ON "public"."notification_targets" ("is_read");

CREATE TABLE "public"."notification_deliveries" (
    "id"                     uuid NOT NULL DEFAULT gen_random_uuid(),
    "notification_target_id" uuid NOT NULL,
    "channel"                text NOT NULL,
    "provider"               text NOT NULL,
    "status"                 text NOT NULL DEFAULT 'pending',
    "sent_at"                timestamptz,
    "delivered_at"           timestamptz,
    "failed_at"              timestamptz,
    "failure_reason"         text,
    "payload"                jsonb NOT NULL DEFAULT '{}'::jsonb,
    "created_at"             timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY ("id"),
    CHECK (jsonb_typeof(payload) = 'object')
);
-- Indexes
CREATE INDEX "notification_deliveries_ix_target"   ON "public"."notification_deliveries" ("notification_target_id");
CREATE INDEX "notification_deliveries_ix_channel"  ON "public"."notification_deliveries" ("channel");
CREATE INDEX "notification_deliveries_ix_provider" ON "public"."notification_deliveries" ("provider");
CREATE INDEX "notification_deliveries_ix_status"   ON "public"."notification_deliveries" ("status");

CREATE TABLE "public"."push_notification_data" (
    "id"          uuid NOT NULL DEFAULT gen_random_uuid(),
    "person_id"   uuid NOT NULL,
    "push_token"  text NOT NULL,
    "device_id"   text,
    "device_name" text,
    "provider"    text NOT NULL DEFAULT 'expo',
    "created_at"  timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at"  timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY ("id")
);
-- Indexes
CREATE INDEX "push_notification_data_ix_person"   ON "public"."push_notification_data" ("person_id");
CREATE INDEX "push_notification_data_ix_device" ON "public"."push_notification_data" ("device_id");
CREATE INDEX "push_notification_data_ix_token"  ON "public"."push_notification_data" ("push_token");

-- =============================================================================
-- Generic record-level access control. roles/role_privileges answer "who can
-- do what"; these two tables answer an orthogonal question, "which specific
-- rows are visible", and apply uniformly to any table via (resource_table,
-- resource_id) rather than a per-table restricted flag. resource_id is text
-- since the underlying PK type varies (uuid for patients, bigint for orders,
-- etc.) — no FK on resource_id itself since it's polymorphic.
-- =============================================================================
CREATE TABLE "public"."restricted_resources" (
    "id"             bigserial NOT NULL,
    "resource_table" text NOT NULL,
    "resource_id"    text NOT NULL,
    "restricted_by"  uuid NOT NULL,
    "created_at"     timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY ("id"),
    UNIQUE ("resource_table", "resource_id")
);

CREATE TABLE "public"."resource_access_grants" (
    "id"             bigserial NOT NULL,
    "resource_table" text NOT NULL,
    "resource_id"    text NOT NULL,
    "user_id"        uuid NOT NULL,
    "granted_by"     uuid NOT NULL,
    "created_at"     timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY ("id"),
    UNIQUE ("resource_table", "resource_id", "user_id")
);

-- =============================================================================
-- Backup records — manifest of DB/log backups written to the ObjectStore
-- =============================================================================
CREATE TABLE "public"."backup_records" (
    "id"         bigserial NOT NULL,
    "kind"       text NOT NULL,          -- 'db' | 'log'
    "key"        text NOT NULL,          -- ObjectStore key, e.g. "backup/db/2026-09-10T030000Z.dump"
    "size_bytes" bigint NOT NULL,
    "status"     text NOT NULL,          -- 'ok' | 'failed'
    "error"      text,
    "created_at" timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY ("id")
);

CREATE INDEX "backup_records_ix_kind_created_at" ON "public"."backup_records" ("kind", "created_at");

-- =============================================================================
-- Extensions — installed third-party integrations and add-ons
-- =============================================================================
CREATE TABLE "public"."extensions" (
    "id"                  uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    "name"                text        UNIQUE NOT NULL,
    "version"             text        NOT NULL,
    "description"         text        NOT NULL DEFAULT '',
    "author"              text        NOT NULL DEFAULT '',
    "category"            text        NOT NULL DEFAULT 'other',
    "required_privileges" jsonb       NOT NULL DEFAULT '[]',
    "subscribe_events"    jsonb       NOT NULL DEFAULT '[]',
    "status"              text        NOT NULL DEFAULT 'installed',
    "is_enabled"          bool        NOT NULL DEFAULT true,
    "auto_update"         bool        NOT NULL DEFAULT false,
    "stop_grace_period"   int         NOT NULL DEFAULT 30,
    "binary_path"         text        NOT NULL DEFAULT 'bin/extension',
    "has_ui"              bool        NOT NULL DEFAULT false,
    "ui_port"             int,
    "ui_path"             text,
    "config"              jsonb       NOT NULL DEFAULT '{}',
    "api_key_id"          text,
    "installed_at"        timestamptz NOT NULL DEFAULT now(),
    "installed_by"        uuid,
    "last_updated_at"     timestamptz,
    "stopped_at"          timestamptz,
    "voided"              bool        NOT NULL DEFAULT false
);

-- Foreign key constraints
-- Schema: public
ALTER TABLE "public"."admissions" ADD CONSTRAINT "fk_admissions_bed_id_beds_id" FOREIGN KEY("bed_id") REFERENCES "public"."beds"("id");
ALTER TABLE "public"."admissions" ADD CONSTRAINT "fk_admissions_created_by_users_id" FOREIGN KEY("created_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."admissions" ADD CONSTRAINT "fk_admissions_diagnosis_id_encounter_diagnosis_id" FOREIGN KEY("diagnosis_id") REFERENCES "public"."encounter_diagnosis"("id");
ALTER TABLE "public"."admissions" ADD CONSTRAINT "fk_admissions_patient_id_patients_id" FOREIGN KEY("patient_id") REFERENCES "public"."patients"("id");
ALTER TABLE "public"."admissions" ADD CONSTRAINT "fk_admissions_visit_id_visits_id" FOREIGN KEY("visit_id") REFERENCES "public"."visits"("id");
ALTER TABLE "public"."admissions" ADD CONSTRAINT "fk_admissions_ward_id_wards_id" FOREIGN KEY("ward_id") REFERENCES "public"."wards"("id");
ALTER TABLE "public"."appointments" ADD CONSTRAINT "fk_appointments_created_by_users_id" FOREIGN KEY("created_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."appointments" ADD CONSTRAINT "fk_appointments_department_id_departments_id" FOREIGN KEY("department_id") REFERENCES "public"."departments"("id");
ALTER TABLE "public"."appointments" ADD CONSTRAINT "fk_appointments_patient_id_patients_id" FOREIGN KEY("patient_id") REFERENCES "public"."patients"("id");
ALTER TABLE "public"."patient_devices" ADD CONSTRAINT "fk_patient_devices_care_episode_id_care_episode_id" FOREIGN KEY("care_episode_id") REFERENCES "public"."care_episode"("id");
ALTER TABLE "public"."patient_devices" ADD CONSTRAINT "fk_patient_devices_created_by_users_id" FOREIGN KEY("created_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."patient_devices" ADD CONSTRAINT "fk_patient_devices_department_id_departments_id" FOREIGN KEY("department_id") REFERENCES "public"."departments"("id");
ALTER TABLE "public"."patient_devices" ADD CONSTRAINT "fk_patient_devices_device_concept_concepts_id" FOREIGN KEY("device_concept") REFERENCES "public"."concepts"("id");
ALTER TABLE "public"."patient_devices" ADD CONSTRAINT "fk_patient_devices_encounter_id_encounters_id" FOREIGN KEY("encounter_id") REFERENCES "public"."encounters"("id");
ALTER TABLE "public"."patient_devices" ADD CONSTRAINT "fk_patient_devices_patient_id_patients_id" FOREIGN KEY("patient_id") REFERENCES "public"."patients"("id");
ALTER TABLE "public"."beds" ADD CONSTRAINT "fk_beds_ward_id_wards_id" FOREIGN KEY("ward_id") REFERENCES "public"."wards"("id");
ALTER TABLE "public"."care_episode" ADD CONSTRAINT "fk_care_episode_condition_concept_concepts_id" FOREIGN KEY("condition_concept") REFERENCES "public"."concepts"("id");
ALTER TABLE "public"."care_episode" ADD CONSTRAINT "fk_care_episode_created_by_users_id" FOREIGN KEY("created_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."care_episode" ADD CONSTRAINT "fk_care_episode_department_id_departments_id" FOREIGN KEY("department_id") REFERENCES "public"."departments"("id");
ALTER TABLE "public"."care_episode" ADD CONSTRAINT "fk_care_episode_patient_id_patients_id" FOREIGN KEY("patient_id") REFERENCES "public"."patients"("id");
ALTER TABLE "public"."clinical_documents" ADD CONSTRAINT "fk_clinical_documents_created_by_users_id" FOREIGN KEY("created_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."clinical_documents" ADD CONSTRAINT "fk_clinical_documents_department_id_departments_id" FOREIGN KEY("department_id") REFERENCES "public"."departments"("id");
ALTER TABLE "public"."clinical_documents" ADD CONSTRAINT "fk_clinical_documents_concept_type_concepts_id" FOREIGN KEY("concept_type") REFERENCES "public"."concepts"("id");
ALTER TABLE "public"."clinical_documents" ADD CONSTRAINT "fk_clinical_documents_encounter_id_encounters_id" FOREIGN KEY("encounter_id") REFERENCES "public"."encounters"("id");
ALTER TABLE "public"."clinical_documents" ADD CONSTRAINT "fk_clinical_documents_order_id_orders_id" FOREIGN KEY("order_id") REFERENCES "public"."orders"("id");
ALTER TABLE "public"."clinical_documents" ADD CONSTRAINT "fk_clinical_documents_patient_id_patients_id" FOREIGN KEY("patient_id") REFERENCES "public"."patients"("id");
ALTER TABLE "public"."clinical_document_templates" ADD CONSTRAINT "fk_clinical_document_templates_concept_type_concepts_id" FOREIGN KEY("concept_type") REFERENCES "public"."concepts"("id");
ALTER TABLE "public"."clinical_documents" ADD CONSTRAINT "fk_clinical_documents_voided_by_users_id" FOREIGN KEY("voided_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."concept_answers" ADD CONSTRAINT "fk_concept_answers_answer_concept_concepts_id" FOREIGN KEY("answer_concept") REFERENCES "public"."concepts"("id");
ALTER TABLE "public"."concept_answers" ADD CONSTRAINT "fk_concept_answers_concept_id_concepts_id" FOREIGN KEY("concept_id") REFERENCES "public"."concepts"("id");
ALTER TABLE "public"."concepts" ADD CONSTRAINT "fk_concepts_concept_class_id_concept_classes_id" FOREIGN KEY("concept_class_id") REFERENCES "public"."concept_classes"("id");
ALTER TABLE "public"."concepts" ADD CONSTRAINT "fk_concepts_created_by_users_id" FOREIGN KEY("created_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."concepts" ADD CONSTRAINT "fk_concepts_datatype_id_concept_datatypes_id" FOREIGN KEY("datatype_id") REFERENCES "public"."concept_datatypes"("id");
ALTER TABLE "public"."concept_names" ADD CONSTRAINT "fk_concept_names_concept_id_concepts_id" FOREIGN KEY("concept_id") REFERENCES "public"."concepts"("id");
ALTER TABLE "public"."concept_descriptions" ADD CONSTRAINT "fk_concept_descriptions_concept_id_concepts_id" FOREIGN KEY("concept_id") REFERENCES "public"."concepts"("id");
ALTER TABLE "public"."concept_numerics" ADD CONSTRAINT "fk_concept_numerics_id_concepts_id" FOREIGN KEY("id") REFERENCES "public"."concepts"("id");
ALTER TABLE "public"."concept_reference_maps" ADD CONSTRAINT "fk_concept_reference_maps_concept_id_concepts_id" FOREIGN KEY("concept_id") REFERENCES "public"."concepts"("id");
ALTER TABLE "public"."concept_reference_maps" ADD CONSTRAINT "fk_concept_reference_maps_concept_reference_term_id_concept_" FOREIGN KEY("concept_reference_term_id") REFERENCES "public"."concept_reference_terms"("id");
ALTER TABLE "public"."concept_reference_terms" ADD CONSTRAINT "fk_concept_reference_terms_concept_source_id_concept_referen" FOREIGN KEY("concept_source_id") REFERENCES "public"."concept_reference_sources"("id");
ALTER TABLE "public"."concepts" ADD CONSTRAINT "fk_concepts_retired_by_users_id" FOREIGN KEY("retired_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."concepts" ADD CONSTRAINT "fk_concepts_updated_by_users_id" FOREIGN KEY("updated_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."concept_sets" ADD CONSTRAINT "fk_concept_sets_member_concept_concepts_id" FOREIGN KEY("member_concept") REFERENCES "public"."concepts"("id");
ALTER TABLE "public"."concept_sets" ADD CONSTRAINT "fk_concept_sets_set_concept_concepts_id" FOREIGN KEY("set_concept") REFERENCES "public"."concepts"("id");
ALTER TABLE "public"."departments" ADD CONSTRAINT "fk_departments_parent_department_id_departments_id" FOREIGN KEY("parent_department_id") REFERENCES "public"."departments"("id");
ALTER TABLE "public"."inventory_dispenses" ADD CONSTRAINT "fk_inventory_dispenses_batch_id_inventory_batches_id" FOREIGN KEY("batch_id") REFERENCES "public"."inventory_batches"("id");
ALTER TABLE "public"."inventory_dispenses" ADD CONSTRAINT "fk_inventory_dispenses_department_id_departments_id" FOREIGN KEY("department_id") REFERENCES "public"."departments"("id");
ALTER TABLE "public"."inventory_dispenses" ADD CONSTRAINT "fk_inventory_dispenses_drug_order_id_drug_orders_id" FOREIGN KEY("drug_order_id") REFERENCES "public"."drug_orders"("id");
ALTER TABLE "public"."inventory_dispenses" ADD CONSTRAINT "fk_inventory_dispenses_inventory_item_id_inventory_items_id" FOREIGN KEY("inventory_item_id") REFERENCES "public"."inventory_items"("id");
ALTER TABLE "public"."inventory_dispenses" ADD CONSTRAINT "fk_inventory_dispenses_order_id_orders_id" FOREIGN KEY("order_id") REFERENCES "public"."orders"("id");
ALTER TABLE "public"."inventory_dispenses" ADD CONSTRAINT "fk_inventory_dispenses_patient_id_patients_id" FOREIGN KEY("patient_id") REFERENCES "public"."patients"("id");
ALTER TABLE "public"."drugs" ADD CONSTRAINT "fk_drugs_concept_id_concepts_id" FOREIGN KEY("concept_id") REFERENCES "public"."concepts"("id");
ALTER TABLE "public"."drug_orders" ADD CONSTRAINT "fk_drug_orders_dose_unit_concept_id_concepts_id" FOREIGN KEY("dose_unit_concept_id") REFERENCES "public"."concepts"("id");
ALTER TABLE "public"."drug_orders" ADD CONSTRAINT "fk_drug_orders_drug_id_drugs_id" FOREIGN KEY("drug_id") REFERENCES "public"."drugs"("id");
ALTER TABLE "public"."drug_orders" ADD CONSTRAINT "fk_drug_orders_duration_units_concepts_id" FOREIGN KEY("duration_units") REFERENCES "public"."concepts"("id");
ALTER TABLE "public"."drug_orders" ADD CONSTRAINT "fk_drug_orders_id_orders_id" FOREIGN KEY("id") REFERENCES "public"."orders"("id");
ALTER TABLE "public"."drug_orders" ADD CONSTRAINT "fk_drug_orders_quantity_units_concepts_id" FOREIGN KEY("quantity_units") REFERENCES "public"."concepts"("id");
ALTER TABLE "public"."drug_orders" ADD CONSTRAINT "fk_drug_orders_dose_route_concept_id_concepts_id" FOREIGN KEY("dose_route_concept_id") REFERENCES "public"."concepts"("id");
ALTER TABLE "public"."encounters" ADD CONSTRAINT "fk_encounters_created_by_users_id" FOREIGN KEY("created_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."encounters" ADD CONSTRAINT "fk_encounters_department_id_departments_id" FOREIGN KEY("department_id") REFERENCES "public"."departments"("id");
ALTER TABLE "public"."encounter_diagnosis" ADD CONSTRAINT "fk_encounter_diagnosis_condition_id_patient_conditions_id" FOREIGN KEY("condition_id") REFERENCES "public"."patient_conditions"("id");
ALTER TABLE "public"."encounter_diagnosis" ADD CONSTRAINT "fk_encounter_diagnosis_created_by_users_id" FOREIGN KEY("created_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."encounter_diagnosis" ADD CONSTRAINT "fk_encounter_diagnosis_diagnosis_concept_concepts_id" FOREIGN KEY("diagnosis_concept") REFERENCES "public"."concepts"("id");
ALTER TABLE "public"."encounter_diagnosis" ADD CONSTRAINT "fk_encounter_diagnosis_encounter_id_encounters_id" FOREIGN KEY("encounter_id") REFERENCES "public"."encounters"("id");
ALTER TABLE "public"."encounter_diagnosis" ADD CONSTRAINT "fk_encounter_diagnosis_patient_id_patients_id" FOREIGN KEY("patient_id") REFERENCES "public"."patients"("id");
ALTER TABLE "public"."encounters" ADD CONSTRAINT "fk_encounters_encounter_type_id_encounter_types_id" FOREIGN KEY("encounter_type_id") REFERENCES "public"."encounter_types"("id");
ALTER TABLE "public"."encounters" ADD CONSTRAINT "fk_encounters_patient_id_patients_id" FOREIGN KEY("patient_id") REFERENCES "public"."patients"("id");
ALTER TABLE "public"."encounter_provider" ADD CONSTRAINT "fk_encounter_provider_encounter_id_encounters_id" FOREIGN KEY("encounter_id") REFERENCES "public"."encounters"("id");
ALTER TABLE "public"."encounter_provider" ADD CONSTRAINT "fk_encounter_provider_encounter_role_id_encounter_roles_id" FOREIGN KEY("encounter_role_id") REFERENCES "public"."encounter_roles"("id");
ALTER TABLE "public"."encounters" ADD CONSTRAINT "fk_encounters_station_id_stations_id" FOREIGN KEY("station_id") REFERENCES "public"."stations"("id");
ALTER TABLE "public"."encounters" ADD CONSTRAINT "fk_encounters_visit_id_visits_id" FOREIGN KEY("visit_id") REFERENCES "public"."visits"("id");
ALTER TABLE "public"."encounters" ADD CONSTRAINT "fk_encounters_voided_by_users_id" FOREIGN KEY("voided_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."imaging_studies" ADD CONSTRAINT "fk_imaging_studies_order_id_orders_id" FOREIGN KEY("order_id") REFERENCES "public"."orders"("id");
ALTER TABLE "public"."inventory_batches" ADD CONSTRAINT "fk_inventory_batches_inventory_item_id_inventory_items_id" FOREIGN KEY("inventory_item_id") REFERENCES "public"."inventory_items"("id");
ALTER TABLE "public"."inventory_item_attributes" ADD CONSTRAINT "fk_inventory_item_attributes_attribute_type_id_inventory_ite" FOREIGN KEY("attribute_type_id") REFERENCES "public"."inventory_item_attribute_types"("id");
ALTER TABLE "public"."inventory_item_attributes" ADD CONSTRAINT "fk_inventory_item_attributes_inventory_item_id_inventory_ite" FOREIGN KEY("inventory_item_id") REFERENCES "public"."inventory_items"("id");
ALTER TABLE "public"."inventory_item_attribute_types" ADD CONSTRAINT "fk_inventory_item_attribute_types_concept_class_id_concept_c" FOREIGN KEY("concept_class_id") REFERENCES "public"."concept_classes"("id");
ALTER TABLE "public"."inventory_item_attribute_types" ADD CONSTRAINT "fk_inventory_item_attribute_types_concept_id_concepts_id" FOREIGN KEY("concept_id") REFERENCES "public"."concepts"("id");
ALTER TABLE "public"."inventory_item_attribute_types" ADD CONSTRAINT "fk_inventory_item_attribute_types_department_id_departments_" FOREIGN KEY("department_id") REFERENCES "public"."departments"("id");
ALTER TABLE "public"."inventory_items" ADD CONSTRAINT "fk_inventory_items_concept_id_concepts_id" FOREIGN KEY("concept_id") REFERENCES "public"."concepts"("id");
ALTER TABLE "public"."inventory_items" ADD CONSTRAINT "fk_inventory_items_created_by_users_id" FOREIGN KEY("created_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."inventory_items" ADD CONSTRAINT "fk_inventory_items_department_id_departments_id" FOREIGN KEY("department_id") REFERENCES "public"."departments"("id");
ALTER TABLE "public"."inventory_items" ADD CONSTRAINT "fk_inventory_items_drug_id_drugs_id" FOREIGN KEY("drug_id") REFERENCES "public"."drugs"("id");
ALTER TABLE "public"."inventory_movements" ADD CONSTRAINT "fk_inventory_movements_batch_id_inventory_batches_id" FOREIGN KEY("batch_id") REFERENCES "public"."inventory_batches"("id");
ALTER TABLE "public"."inventory_movements" ADD CONSTRAINT "fk_inventory_movements_department_id_departments_id" FOREIGN KEY("department_id") REFERENCES "public"."departments"("id");
ALTER TABLE "public"."inventory_movements" ADD CONSTRAINT "fk_inventory_movements_inventory_item_id_inventory_items_id" FOREIGN KEY("inventory_item_id") REFERENCES "public"."inventory_items"("id");
ALTER TABLE "public"."inventory_movements" ADD CONSTRAINT "fk_inventory_movements_performed_by_users_id" FOREIGN KEY("performed_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."obs" ADD CONSTRAINT "fk_obs_care_episode_id_care_episode_id" FOREIGN KEY("care_episode_id") REFERENCES "public"."care_episode"("id");
ALTER TABLE "public"."obs" ADD CONSTRAINT "fk_obs_concept_id_concepts_id" FOREIGN KEY("concept_id") REFERENCES "public"."concepts"("id");
ALTER TABLE "public"."obs" ADD CONSTRAINT "fk_obs_created_by_users_id" FOREIGN KEY("created_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."obs" ADD CONSTRAINT "fk_obs_encounter_id_encounters_id" FOREIGN KEY("encounter_id") REFERENCES "public"."encounters"("id");
ALTER TABLE "public"."obs" ADD CONSTRAINT "fk_obs_obs_group_id_obs_id" FOREIGN KEY("obs_group_id") REFERENCES "public"."obs"("id");
ALTER TABLE "public"."obs" ADD CONSTRAINT "fk_obs_order_id_orders_id" FOREIGN KEY("order_id") REFERENCES "public"."orders"("id");
ALTER TABLE "public"."obs" ADD CONSTRAINT "fk_obs_patient_id_patients_id" FOREIGN KEY("patient_id") REFERENCES "public"."patients"("id");
ALTER TABLE "public"."obs" ADD CONSTRAINT "fk_obs_previous_version_obs_id" FOREIGN KEY("previous_version") REFERENCES "public"."obs"("id");
ALTER TABLE "public"."obs" ADD CONSTRAINT "fk_obs_specimen_id_specimens_id" FOREIGN KEY("specimen_id") REFERENCES "public"."specimens"("id");
ALTER TABLE "public"."obs" ADD CONSTRAINT "fk_obs_value_coded_concepts_id" FOREIGN KEY("value_coded") REFERENCES "public"."concepts"("id");
ALTER TABLE "public"."obs" ADD CONSTRAINT "fk_obs_voided_by_users_id" FOREIGN KEY("voided_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."order_attributes" ADD CONSTRAINT "fk_order_attributes_attribute_type_id_order_attribute_types_" FOREIGN KEY("attribute_type_id") REFERENCES "public"."order_attribute_types"("id");
ALTER TABLE "public"."order_attributes" ADD CONSTRAINT "fk_order_attributes_order_id_orders_id" FOREIGN KEY("order_id") REFERENCES "public"."orders"("id");
ALTER TABLE "public"."order_attribute_types" ADD CONSTRAINT "fk_order_attribute_types_concept_class_id_concept_classes_id" FOREIGN KEY("concept_class_id") REFERENCES "public"."concept_classes"("id");
ALTER TABLE "public"."order_attribute_types" ADD CONSTRAINT "fk_order_attribute_types_concept_id_concepts_id" FOREIGN KEY("concept_id") REFERENCES "public"."concepts"("id");
ALTER TABLE "public"."order_attribute_types" ADD CONSTRAINT "fk_order_attribute_types_department_id_departments_id" FOREIGN KEY("department_id") REFERENCES "public"."departments"("id");
ALTER TABLE "public"."order_groups" ADD CONSTRAINT "fk_order_groups_created_by_users_id" FOREIGN KEY("created_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."order_groups" ADD CONSTRAINT "fk_order_groups_encounter_id_encounters_id" FOREIGN KEY("encounter_id") REFERENCES "public"."encounters"("id");
ALTER TABLE "public"."order_groups" ADD CONSTRAINT "fk_order_groups_patient_id_patients_id" FOREIGN KEY("patient_id") REFERENCES "public"."patients"("id");
ALTER TABLE "public"."orderable_attributes" ADD CONSTRAINT "fk_orderable_attributes_attribute_type_id_orderable_attribut" FOREIGN KEY("attribute_type_id") REFERENCES "public"."orderable_attribute_types"("id");
ALTER TABLE "public"."orderable_attributes" ADD CONSTRAINT "fk_orderable_attributes_orderable_id_orderables_id" FOREIGN KEY("orderable_id") REFERENCES "public"."orderables"("id");
ALTER TABLE "public"."orderable_attribute_types" ADD CONSTRAINT "fk_orderable_attribute_types_concept_class_id_concept_classe" FOREIGN KEY("concept_class_id") REFERENCES "public"."concept_classes"("id");
ALTER TABLE "public"."orderable_attribute_types" ADD CONSTRAINT "fk_orderable_attribute_types_concept_id_concepts_id" FOREIGN KEY("concept_id") REFERENCES "public"."concepts"("id");
ALTER TABLE "public"."orderable_attribute_types" ADD CONSTRAINT "fk_orderable_attribute_types_department_id_departments_id" FOREIGN KEY("department_id") REFERENCES "public"."departments"("id");
ALTER TABLE "public"."orderables" ADD CONSTRAINT "fk_orderables_concept_id_concepts_id" FOREIGN KEY("concept_id") REFERENCES "public"."concepts"("id");
ALTER TABLE "public"."orderables" ADD CONSTRAINT "fk_orderables_created_by_users_id" FOREIGN KEY("created_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."orderables" ADD CONSTRAINT "fk_orderables_department_id_departments_id" FOREIGN KEY("department_id") REFERENCES "public"."departments"("id");
ALTER TABLE "public"."orderables" ADD CONSTRAINT "fk_orderables_inventory_item_id_inventory_items_id" FOREIGN KEY("inventory_item_id") REFERENCES "public"."inventory_items"("id");
ALTER TABLE "public"."orders" ADD CONSTRAINT "fk_orders_concept_id_concepts_id" FOREIGN KEY("concept_id") REFERENCES "public"."concepts"("id");
ALTER TABLE "public"."orders" ADD CONSTRAINT "fk_orders_created_by_users_id" FOREIGN KEY("created_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."orders" ADD CONSTRAINT "fk_orders_department_id_departments_id" FOREIGN KEY("department_id") REFERENCES "public"."departments"("id");
ALTER TABLE "public"."orders" ADD CONSTRAINT "fk_orders_encounter_id_encounters_id" FOREIGN KEY("encounter_id") REFERENCES "public"."encounters"("id");
ALTER TABLE "public"."orders" ADD CONSTRAINT "fk_orders_fulfilling_encounter_id_encounters_id" FOREIGN KEY("fulfilling_encounter_id") REFERENCES "public"."encounters"("id");
ALTER TABLE "public"."orders" ADD CONSTRAINT "fk_orders_order_group_id_order_groups_id" FOREIGN KEY("order_group_id") REFERENCES "public"."order_groups"("id");
ALTER TABLE "public"."orders" ADD CONSTRAINT "fk_orders_order_reason_concept_id_concepts_id" FOREIGN KEY("order_reason_concept_id") REFERENCES "public"."concepts"("id");
ALTER TABLE "public"."orders" ADD CONSTRAINT "fk_orders_orderable_id_orderables_id" FOREIGN KEY("orderable_id") REFERENCES "public"."orderables"("id");
ALTER TABLE "public"."orders" ADD CONSTRAINT "fk_orders_patient_id_patients_id" FOREIGN KEY("patient_id") REFERENCES "public"."patients"("id");
ALTER TABLE "public"."orders" ADD CONSTRAINT "fk_orders_previous_order_id_orders_id" FOREIGN KEY("previous_order_id") REFERENCES "public"."orders"("id");
ALTER TABLE "public"."orders" ADD CONSTRAINT "fk_orders_voided_by_users_id" FOREIGN KEY("voided_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."orders" ADD CONSTRAINT "fk_orders_station_id_stations_id" FOREIGN KEY("station_id") REFERENCES "public"."stations"("id");
ALTER TABLE "public"."person_attribute_types" ADD CONSTRAINT "fk_person_attribute_types_concept_domain_concepts_id" FOREIGN KEY("concept_domain") REFERENCES "public"."concepts"("id");
ALTER TABLE "public"."patient_allergies" ADD CONSTRAINT "fk_patient_allergies_patient_id_patients_id" FOREIGN KEY("patient_id") REFERENCES "public"."patients"("id");
ALTER TABLE "public"."patient_allergies" ADD CONSTRAINT "fk_patient_allergies_encounter_id_encounters_id" FOREIGN KEY("encounter_id") REFERENCES "public"."encounters"("id");
ALTER TABLE "public"."patient_allergies" ADD CONSTRAINT "fk_patient_allergies_allergen_concept_concepts_id" FOREIGN KEY("allergen_concept") REFERENCES "public"."concepts"("id");
ALTER TABLE "public"."patient_allergies" ADD CONSTRAINT "fk_patient_allergies_reaction_concept_concepts_id" FOREIGN KEY("reaction_concept") REFERENCES "public"."concepts"("id");
ALTER TABLE "public"."patient_allergies" ADD CONSTRAINT "fk_patient_allergies_created_by_users_id" FOREIGN KEY("created_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."patient_allergies" ADD CONSTRAINT "fk_patient_allergies_voided_by_users_id" FOREIGN KEY("voided_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."patient_conditions" ADD CONSTRAINT "fk_patient_conditions_condition_concept_concepts_id" FOREIGN KEY("condition_concept") REFERENCES "public"."concepts"("id");
ALTER TABLE "public"."patient_conditions" ADD CONSTRAINT "fk_patient_conditions_category_concept_concepts_id" FOREIGN KEY("category_concept") REFERENCES "public"."concepts"("id");
ALTER TABLE "public"."patient_conditions" ADD CONSTRAINT "fk_patient_conditions_created_by_users_id" FOREIGN KEY("created_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."patient_conditions" ADD CONSTRAINT "fk_patient_conditions_encounter_id_encounters_id" FOREIGN KEY("encounter_id") REFERENCES "public"."encounters"("id");
ALTER TABLE "public"."patient_conditions" ADD CONSTRAINT "fk_patient_conditions_patient_id_patients_id" FOREIGN KEY("patient_id") REFERENCES "public"."patients"("id");
ALTER TABLE "public"."patients" ADD CONSTRAINT "fk_patients_created_by_users_id" FOREIGN KEY("created_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."patients" ADD CONSTRAINT "fk_patients_id_persons_id" FOREIGN KEY("id") REFERENCES "public"."persons"("id");
ALTER TABLE "public"."patient_identifiers" ADD CONSTRAINT "fk_patient_identifiers_identifier_type_id_patient_identifier" FOREIGN KEY("identifier_type_id") REFERENCES "public"."patient_identifier_types"("id");
ALTER TABLE "public"."patient_identifiers" ADD CONSTRAINT "fk_patient_identifiers_patient_id_patients_id" FOREIGN KEY("patient_id") REFERENCES "public"."patients"("id");
ALTER TABLE "public"."patient_queues" ADD CONSTRAINT "fk_patient_queues_department_id_departments_id" FOREIGN KEY("department_id") REFERENCES "public"."departments"("id");
ALTER TABLE "public"."patient_queues" ADD CONSTRAINT "fk_patient_queues_patient_id_patients_id" FOREIGN KEY("patient_id") REFERENCES "public"."patients"("id");
ALTER TABLE "public"."patient_queues" ADD CONSTRAINT "fk_patient_queues_visit_id_visits_id" FOREIGN KEY("visit_id") REFERENCES "public"."visits"("id");
ALTER TABLE "public"."patients" ADD CONSTRAINT "fk_patients_voided_by_users_id" FOREIGN KEY("voided_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."person_addresses" ADD CONSTRAINT "fk_person_addresses_person_id_persons_id" FOREIGN KEY("person_id") REFERENCES "public"."persons"("id");
ALTER TABLE "public"."person_attributes" ADD CONSTRAINT "fk_person_attributes_attribute_type_id_person_attribute_type" FOREIGN KEY("attribute_type_id") REFERENCES "public"."person_attribute_types"("id");
ALTER TABLE "public"."person_attributes" ADD CONSTRAINT "fk_person_attributes_person_id_persons_id" FOREIGN KEY("person_id") REFERENCES "public"."persons"("id");
ALTER TABLE "public"."persons" ADD CONSTRAINT "fk_persons_cause_of_death_concepts_id" FOREIGN KEY("cause_of_death") REFERENCES "public"."concepts"("id");
ALTER TABLE "public"."persons" ADD CONSTRAINT "fk_persons_created_by_users_id" FOREIGN KEY("created_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."persons" ADD CONSTRAINT "fk_persons_voided_by_users_id" FOREIGN KEY("voided_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."relationships" ADD CONSTRAINT "fk_relationships_person_a_persons_id" FOREIGN KEY("person_a") REFERENCES "public"."persons"("id");
ALTER TABLE "public"."relationships" ADD CONSTRAINT "fk_relationships_person_b_persons_id" FOREIGN KEY("person_b") REFERENCES "public"."persons"("id");
ALTER TABLE "public"."relationships" ADD CONSTRAINT "fk_relationships_relationship_type_id_relationship_types_id" FOREIGN KEY("relationship_type_id") REFERENCES "public"."relationship_types"("id");
ALTER TABLE "public"."specimens" ADD CONSTRAINT "fk_specimens_order_id_orders_id" FOREIGN KEY("order_id") REFERENCES "public"."orders"("id");
ALTER TABLE "public"."stations" ADD CONSTRAINT "fk_stations_department_id_departments_id" FOREIGN KEY("department_id") REFERENCES "public"."departments"("id");
ALTER TABLE "public"."clinical_procedures" ADD CONSTRAINT "fk_clinical_procedures_care_episode_id_care_episode_id" FOREIGN KEY("care_episode_id") REFERENCES "public"."care_episode"("id");
ALTER TABLE "public"."clinical_procedures" ADD CONSTRAINT "fk_clinical_procedures_created_by_users_id" FOREIGN KEY("created_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."clinical_procedures" ADD CONSTRAINT "fk_clinical_procedures_department_id_departments_id" FOREIGN KEY("department_id") REFERENCES "public"."departments"("id");
ALTER TABLE "public"."clinical_procedures" ADD CONSTRAINT "fk_clinical_procedures_encounter_id_encounters_id" FOREIGN KEY("encounter_id") REFERENCES "public"."encounters"("id");
ALTER TABLE "public"."clinical_procedures" ADD CONSTRAINT "fk_clinical_procedures_patient_id_patients_id" FOREIGN KEY("patient_id") REFERENCES "public"."patients"("id");
ALTER TABLE "public"."clinical_procedures" ADD CONSTRAINT "fk_clinical_procedures_procedure_concept_concepts_id" FOREIGN KEY("procedure_concept") REFERENCES "public"."concepts"("id");
ALTER TABLE "public"."clinical_sessions" ADD CONSTRAINT "fk_clinical_sessions_care_episode_id_care_episode_id" FOREIGN KEY("care_episode_id") REFERENCES "public"."care_episode"("id");
ALTER TABLE "public"."clinical_sessions" ADD CONSTRAINT "fk_clinical_sessions_created_by_users_id" FOREIGN KEY("created_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."clinical_sessions" ADD CONSTRAINT "fk_clinical_sessions_department_id_departments_id" FOREIGN KEY("department_id") REFERENCES "public"."departments"("id");
ALTER TABLE "public"."clinical_sessions" ADD CONSTRAINT "fk_clinical_sessions_encounter_id_encounters_id" FOREIGN KEY("encounter_id") REFERENCES "public"."encounters"("id");
ALTER TABLE "public"."clinical_sessions" ADD CONSTRAINT "fk_clinical_sessions_patient_id_patients_id" FOREIGN KEY("patient_id") REFERENCES "public"."patients"("id");
ALTER TABLE "public"."users" ADD CONSTRAINT "fk_users_created_by_users_id" FOREIGN KEY("created_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."user_settings" ADD CONSTRAINT "fk_user_settings_user_id_users_id" FOREIGN KEY("user_id") REFERENCES "public"."users"("id");
ALTER TABLE "public"."users" ADD CONSTRAINT "fk_users_person_id_persons_id" FOREIGN KEY("person_id") REFERENCES "public"."persons"("id");
ALTER TABLE "public"."users" ADD CONSTRAINT "fk_users_retired_by_users_id" FOREIGN KEY("retired_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."users" ADD CONSTRAINT "fk_users_role_id_roles_id" FOREIGN KEY("role_id") REFERENCES "public"."roles"("id");
ALTER TABLE "public"."visits" ADD CONSTRAINT "fk_visits_created_by_users_id" FOREIGN KEY("created_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."visits" ADD CONSTRAINT "fk_visits_department_id_departments_id" FOREIGN KEY("department_id") REFERENCES "public"."departments"("id");
ALTER TABLE "public"."visits" ADD CONSTRAINT "fk_visits_patient_id_patients_id" FOREIGN KEY("patient_id") REFERENCES "public"."patients"("id");
ALTER TABLE "public"."visits" ADD CONSTRAINT "fk_visits_visit_type_id_visit_types_id" FOREIGN KEY("visit_type_id") REFERENCES "public"."visit_types"("id");
ALTER TABLE "public"."visits" ADD CONSTRAINT "fk_visits_voided_by_users_id" FOREIGN KEY("voided_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."visitors" ADD CONSTRAINT "fk_visitors_admission_id_admissions_id" FOREIGN KEY("admission_id") REFERENCES "public"."admissions"("id");
ALTER TABLE "public"."visitors" ADD CONSTRAINT "fk_visitors_identifier_type_id_patient_identifier_types_id" FOREIGN KEY("identifier_type_id") REFERENCES "public"."patient_identifier_types"("id");
ALTER TABLE "public"."visitors" ADD CONSTRAINT "fk_visitors_relationship_type_id_relationship_types_id" FOREIGN KEY("relationship_type_id") REFERENCES "public"."relationship_types"("id");
ALTER TABLE "public"."visitors" ADD CONSTRAINT "fk_visitors_id_persons_id" FOREIGN KEY("id") REFERENCES "public"."persons"("id");
ALTER TABLE "public"."wards" ADD CONSTRAINT "fk_wards_department_id_departments_id" FOREIGN KEY("department_id") REFERENCES "public"."departments"("id");
ALTER TABLE "public"."devices" ADD CONSTRAINT "fk_devices_station_id_stations_id" FOREIGN KEY("station_id") REFERENCES "public"."stations"("id");
ALTER TABLE "public"."devices" ADD CONSTRAINT "fk_devices_department_id_departments_id" FOREIGN KEY("department_id") REFERENCES "public"."departments"("id");
ALTER TABLE "public"."role_privileges" ADD CONSTRAINT "fk_role_privileges_role_id_roles_id" FOREIGN KEY("role_id") REFERENCES "public"."roles"("id");
ALTER TABLE "public"."users" ADD CONSTRAINT "fk_users_department_id_departments_id" FOREIGN KEY("department_id") REFERENCES "public"."departments"("id");
ALTER TABLE "public"."orders" ADD CONSTRAINT "fk_orders_orderer_staff_id_users_id" FOREIGN KEY("orderer_staff_id") REFERENCES "public"."users"("id");
ALTER TABLE "public"."orders" ADD CONSTRAINT "fk_orders_fulfilled_by_users_id" FOREIGN KEY("fulfilled_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."departments" ADD CONSTRAINT "fk_departments_department_head_id_users_id" FOREIGN KEY("department_head_id") REFERENCES "public"."users"("id");
ALTER TABLE "public"."inventory_dispenses" ADD CONSTRAINT "fk_inventory_dispenses_dispensed_by_users_id" FOREIGN KEY("dispensed_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."obs" ADD CONSTRAINT "fk_obs_reported_by_users_id" FOREIGN KEY("reported_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."obs" ADD CONSTRAINT "fk_obs_verified_by_users_id" FOREIGN KEY("verified_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."encounter_diagnosis" ADD CONSTRAINT "fk_encounter_diagnosis_diagnosed_by_users_id" FOREIGN KEY("diagnosed_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."clinical_sessions" ADD CONSTRAINT "fk_clinical_sessions_therapist_id_users_id" FOREIGN KEY("therapist_id") REFERENCES "public"."users"("id");
ALTER TABLE "public"."patient_devices" ADD CONSTRAINT "fk_patient_devices_fabricated_by_users_id" FOREIGN KEY("fabricated_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."appointments" ADD CONSTRAINT "fk_appointments_staff_id_users_id" FOREIGN KEY("staff_id") REFERENCES "public"."users"("id");
ALTER TABLE "public"."care_episode" ADD CONSTRAINT "fk_care_episode_lead_staff_id_users_id" FOREIGN KEY("lead_staff_id") REFERENCES "public"."users"("id");
ALTER TABLE "public"."clinical_procedures" ADD CONSTRAINT "fk_clinical_procedures_surgeon_id_users_id" FOREIGN KEY("surgeon_id") REFERENCES "public"."users"("id");
ALTER TABLE "public"."clinical_procedures" ADD CONSTRAINT "fk_clinical_procedures_assistant_id_users_id" FOREIGN KEY("assistant_id") REFERENCES "public"."users"("id");
ALTER TABLE "public"."clinical_procedures" ADD CONSTRAINT "fk_clinical_procedures_anaesthetist_id_users_id" FOREIGN KEY("anaesthetist_id") REFERENCES "public"."users"("id");
ALTER TABLE "public"."encounter_provider" ADD CONSTRAINT "fk_encounter_provider_staff_id_users_id" FOREIGN KEY("staff_id") REFERENCES "public"."users"("id");
ALTER TABLE "public"."admissions" ADD CONSTRAINT "fk_admissions_admitted_by_users_id" FOREIGN KEY("admitted_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."specimens" ADD CONSTRAINT "fk_specimens_collected_by_users_id" FOREIGN KEY("collected_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."clinical_documents" ADD CONSTRAINT "fk_clinical_documents_author_id_users_id" FOREIGN KEY("author_id") REFERENCES "public"."users"("id");
ALTER TABLE "public"."users" ADD CONSTRAINT "fk_users_specialty_concepts_id" FOREIGN KEY("specialty") REFERENCES "public"."concepts"("id");
ALTER TABLE "public"."persons" ADD CONSTRAINT "fk_persons_updated_by_users_id" FOREIGN KEY("updated_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."orderables" ADD CONSTRAINT "fk_orderables_updated_by_users_id" FOREIGN KEY("updated_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."clinical_documents" ADD CONSTRAINT "fk_clinical_documents_updated_by_users_id" FOREIGN KEY("updated_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."inventory_items" ADD CONSTRAINT "fk_inventory_items_updated_by_users_id" FOREIGN KEY("updated_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."audit_logs" ADD CONSTRAINT "fk_audit_logs_performed_by_users_id" FOREIGN KEY("performed_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."form_definitions" ADD CONSTRAINT "fk_form_definitions_concept_type_concepts_id" FOREIGN KEY("concept_type") REFERENCES "public"."concepts"("id");
ALTER TABLE "public"."form_definitions" ADD CONSTRAINT "fk_form_definitions_department_id_departments_id" FOREIGN KEY("department_id") REFERENCES "public"."departments"("id");
ALTER TABLE "public"."form_definitions" ADD CONSTRAINT "fk_form_definitions_encounter_type_id_encounter_types_id" FOREIGN KEY("encounter_type_id") REFERENCES "public"."encounter_types"("id");
ALTER TABLE "public"."form_definitions" ADD CONSTRAINT "fk_form_definitions_created_by_users_id" FOREIGN KEY("created_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."form_definitions" ADD CONSTRAINT "fk_form_definitions_updated_by_users_id" FOREIGN KEY("updated_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."form_fields" ADD CONSTRAINT "fk_form_fields_form_id_form_definitions_id" FOREIGN KEY("form_id") REFERENCES "public"."form_definitions"("id");
ALTER TABLE "public"."form_fields" ADD CONSTRAINT "fk_form_fields_parent_field_id_form_fields_id" FOREIGN KEY("parent_field_id") REFERENCES "public"."form_fields"("id");
ALTER TABLE "public"."form_fields" ADD CONSTRAINT "fk_form_fields_concept_id_concepts_id" FOREIGN KEY("concept_id") REFERENCES "public"."concepts"("id");
ALTER TABLE "public"."form_submissions" ADD CONSTRAINT "fk_form_submissions_form_id_form_definitions_id" FOREIGN KEY("form_id") REFERENCES "public"."form_definitions"("id");
ALTER TABLE "public"."form_submissions" ADD CONSTRAINT "fk_form_submissions_patient_id_patients_id" FOREIGN KEY("patient_id") REFERENCES "public"."patients"("id");
ALTER TABLE "public"."form_submissions" ADD CONSTRAINT "fk_form_submissions_encounter_id_encounters_id" FOREIGN KEY("encounter_id") REFERENCES "public"."encounters"("id");
ALTER TABLE "public"."form_submissions" ADD CONSTRAINT "fk_form_submissions_submitted_by_users_id" FOREIGN KEY("submitted_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."form_submissions" ADD CONSTRAINT "fk_form_submissions_created_by_users_id" FOREIGN KEY("created_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."form_submissions" ADD CONSTRAINT "fk_form_submissions_voided_by_users_id" FOREIGN KEY("voided_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."obs" ADD CONSTRAINT "fk_obs_form_submission_id_form_submissions_id" FOREIGN KEY("form_submission_id") REFERENCES "public"."form_submissions"("id");
ALTER TABLE "public"."obs" ADD CONSTRAINT "fk_obs_form_field_id_form_fields_id" FOREIGN KEY("form_field_id") REFERENCES "public"."form_fields"("id");
ALTER TABLE "public"."obs" ADD CONSTRAINT "fk_obs_signer_person_id_persons_id" FOREIGN KEY("signer_person_id") REFERENCES "public"."persons"("id");
ALTER TABLE "public"."bills" ADD CONSTRAINT "fk_bills_patient_id_patients_id" FOREIGN KEY("patient_id") REFERENCES "public"."patients"("id");
ALTER TABLE "public"."bills" ADD CONSTRAINT "fk_bills_visit_id_visits_id" FOREIGN KEY("visit_id") REFERENCES "public"."visits"("id");
ALTER TABLE "public"."bills" ADD CONSTRAINT "fk_bills_created_by_users_id" FOREIGN KEY("created_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."bills" ADD CONSTRAINT "fk_bills_updated_by_users_id" FOREIGN KEY("updated_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."bills" ADD CONSTRAINT "fk_bills_voided_by_users_id" FOREIGN KEY("voided_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."bill_items" ADD CONSTRAINT "fk_bill_items_bill_id_bills_id" FOREIGN KEY("bill_id") REFERENCES "public"."bills"("id");
ALTER TABLE "public"."bill_items" ADD CONSTRAINT "fk_bill_items_order_id_orders_id" FOREIGN KEY("order_id") REFERENCES "public"."orders"("id");
ALTER TABLE "public"."transactions" ADD CONSTRAINT "fk_transactions_provider_payment_providers_provider_name" FOREIGN KEY("provider") REFERENCES "public"."payment_providers"("provider_name");
ALTER TABLE "public"."payment_events" ADD CONSTRAINT "fk_payment_events_transaction_id_transactions_id" FOREIGN KEY("transaction_id") REFERENCES "public"."transactions"("id");
ALTER TABLE "public"."payments" ADD CONSTRAINT "fk_payments_transaction_id_transactions_id" FOREIGN KEY("transaction_id") REFERENCES "public"."transactions"("id");
ALTER TABLE "public"."notification_targets" ADD CONSTRAINT "fk_notification_targets_notification_id_notifications_id" FOREIGN KEY("notification_id") REFERENCES "public"."notifications"("id");
ALTER TABLE "public"."notification_targets" ADD CONSTRAINT "fk_notification_targets_person_id_persons_id" FOREIGN KEY("person_id") REFERENCES "public"."persons"("id");
ALTER TABLE "public"."notification_deliveries" ADD CONSTRAINT "fk_notification_deliveries_target_id_notification_targets_id" FOREIGN KEY("notification_target_id") REFERENCES "public"."notification_targets"("id");
ALTER TABLE "public"."push_notification_data" ADD CONSTRAINT "fk_push_notification_data_person_id_persons_id" FOREIGN KEY("person_id") REFERENCES "public"."persons"("id");
ALTER TABLE "public"."restricted_resources" ADD CONSTRAINT "fk_restricted_resources_restricted_by_users_id" FOREIGN KEY("restricted_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."resource_access_grants" ADD CONSTRAINT "fk_resource_access_grants_user_id_users_id" FOREIGN KEY("user_id") REFERENCES "public"."users"("id");
ALTER TABLE "public"."resource_access_grants" ADD CONSTRAINT "fk_resource_access_grants_granted_by_users_id" FOREIGN KEY("granted_by") REFERENCES "public"."users"("id");
ALTER TABLE "public"."extensions" ADD CONSTRAINT "fk_extensions_installed_by_users_id" FOREIGN KEY("installed_by") REFERENCES "public"."users"("id") ON DELETE SET NULL;
-- =============================================================================
-- Files — one reusable store for every uploaded file in the system:
-- person avatars and ID scans, inventory/drug/orderable photos, patient
-- documents (referral letters, external lab reports, consent forms), clinical
-- document attachments and the installation logo. Polymorphic on
-- (resource_table, resource_id) exactly like restricted_resources: no FK on
-- resource_id since the owning PK type varies (uuid, bigint, serial).
-- kind is application-defined text (avatar, gallery, document, attachment,
-- logo, ...); which kinds a table accepts, how many of each, and which
-- content types, is declared in code (pkg/files). Single-file kinds (avatar,
-- logo) are enforced by a partial unique index so a re-upload has to void the
-- old row. width/height are only set for images. object_key is the
-- ObjectStore key; the bytes are served by GET /v1/files/:id/content so URLs
-- stay stable across storage providers.
-- =============================================================================
CREATE TABLE "public"."files" (
    "id"             uuid NOT NULL DEFAULT gen_random_uuid(),
    "resource_table" text NOT NULL,
    "resource_id"    text NOT NULL,
    "kind"           text NOT NULL DEFAULT 'gallery',
    "object_key"     text NOT NULL,
    "file_name"      text,
    "content_type"   text NOT NULL,
    "size_bytes"     bigint NOT NULL,
    "width"          int,
    "height"         int,
    "caption"        text,
    "display_order"  int NOT NULL DEFAULT 0,
    "is_primary"     boolean NOT NULL DEFAULT false,
    "uploaded_by"    uuid,
    "created_at"     timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "voided"         boolean NOT NULL DEFAULT false,
    PRIMARY KEY ("id")
);
CREATE INDEX "files_ix_resource" ON "public"."files" ("resource_table", "resource_id", "kind") WHERE NOT "voided";
CREATE UNIQUE INDEX "files_ux_single_kind" ON "public"."files" ("resource_table", "resource_id", "kind") WHERE "kind" IN ('avatar', 'logo') AND NOT "voided";
CREATE UNIQUE INDEX "files_ux_primary" ON "public"."files" ("resource_table", "resource_id", "kind") WHERE "is_primary" AND NOT "voided";
ALTER TABLE "public"."files" ADD CONSTRAINT "fk_files_uploaded_by_users_id" FOREIGN KEY("uploaded_by") REFERENCES "public"."users"("id") ON DELETE SET NULL;

-- =============================================================================
-- How the generic model expresses each department (no DDL required):
--   LAB    : orderable(concept class 'LabTest', dept=Laboratory). order -> obs
--            results per analyte concept; specimen tracks the sample.
--   IMAGING: orderable(class 'ImagingExam', dept=Radiology). order -> imaging_study
--            (DICOM) + clinical_document (the report). Measurements -> obs.
--   PHARMACY: orderable(class 'Drug') -> orders + drug_order (typed dose).
--   THERAPY/REHAB/NEW DEPT: define its concepts + orderables + attribute types.
--            Orders, results (obs), and reports (clinical_document) work as-is.
-- =============================================================================
