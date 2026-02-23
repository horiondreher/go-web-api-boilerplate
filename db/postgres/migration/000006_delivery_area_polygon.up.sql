BEGIN;

ALTER TABLE "delivery_area"
    ADD COLUMN "polygon_points" JSONB NOT NULL DEFAULT '[]'::jsonb;

COMMIT;
