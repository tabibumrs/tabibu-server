-- notifications.deleted and notification_targets.deleted_at predate the
-- voided-bool soft-delete convention (design.md §7). Bring both tables in
-- line: notifications.deleted -> notifications.voided (rename only, already
-- a bool), notification_targets.deleted_at -> notification_targets.voided
-- (timestamp -> bool, since every other soft-deletable table uses a plain
-- bool + the row's own created_at, not a dedicated deleted_at).

ALTER TABLE "public"."notifications" RENAME COLUMN "deleted" TO "voided";
ALTER INDEX "notifications_ix_deleted" RENAME TO "notifications_ix_voided";

ALTER TABLE "public"."notification_targets" ADD COLUMN "voided" boolean NOT NULL DEFAULT false;
UPDATE "public"."notification_targets" SET "voided" = true WHERE "deleted_at" IS NOT NULL;
ALTER TABLE "public"."notification_targets" DROP COLUMN "deleted_at";
