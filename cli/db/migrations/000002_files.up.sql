-- =============================================================================
-- v6.6: files — one reusable store for every uploaded file in the system:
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
