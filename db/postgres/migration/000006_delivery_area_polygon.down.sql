BEGIN;

ALTER TABLE "delivery_area"
    DROP COLUMN IF EXISTS "polygon_points";

COMMIT;
