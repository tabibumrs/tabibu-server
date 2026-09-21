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
