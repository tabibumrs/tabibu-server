ALTER TABLE "public"."notification_targets" ADD COLUMN "deleted_at" timestamptz;
UPDATE "public"."notification_targets" SET "deleted_at" = now() WHERE "voided" = true;
ALTER TABLE "public"."notification_targets" DROP COLUMN "voided";

ALTER INDEX "notifications_ix_voided" RENAME TO "notifications_ix_deleted";
ALTER TABLE "public"."notifications" RENAME COLUMN "voided" TO "deleted";
