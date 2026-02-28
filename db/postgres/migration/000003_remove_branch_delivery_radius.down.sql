BEGIN;

ALTER TABLE "branch"
ADD COLUMN "delivery_radius_km" DOUBLE PRECISION NOT NULL DEFAULT 5;

ALTER TABLE "branch"
ADD CONSTRAINT "chk_branch_delivery_radius_km" CHECK ("delivery_radius_km" > 0 AND "delivery_radius_km" <= 50);

COMMIT;
