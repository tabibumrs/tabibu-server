ALTER TABLE "public"."orders" DROP CONSTRAINT IF EXISTS "fk_orders_station_id_stations_id";
ALTER TABLE "public"."orders" DROP COLUMN IF EXISTS "station_id";

ALTER TABLE "public"."orderables" DROP CONSTRAINT IF EXISTS "fk_orderables_inventory_item_id_inventory_items_id";
ALTER TABLE "public"."orderables" DROP COLUMN IF EXISTS "inventory_item_id";
