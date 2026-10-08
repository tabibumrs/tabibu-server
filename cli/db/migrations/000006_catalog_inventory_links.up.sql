ALTER TABLE "public"."orderables" ADD COLUMN "inventory_item_id" uuid;
ALTER TABLE "public"."orderables" ADD CONSTRAINT "fk_orderables_inventory_item_id_inventory_items_id"
    FOREIGN KEY("inventory_item_id") REFERENCES "public"."inventory_items"("id");

ALTER TABLE "public"."orders" ADD COLUMN "station_id" bigint;
ALTER TABLE "public"."orders" ADD CONSTRAINT "fk_orders_station_id_stations_id"
    FOREIGN KEY("station_id") REFERENCES "public"."stations"("id");
